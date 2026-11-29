// Pacote gemini - conversa com a API do Gemini (Google)
//
// Ele faz duas coisas para o projeto:
//  1. Embedding: transforma um texto em um vetor de números (o "significado" do texto)
//  2. Geração:   escreve uma resposta em português a partir de um prompt
//
// Usamos apenas a biblioteca padrão do Go (net/http + JSON), sem instalar nada extra. Assim dá para ver exatamente o que é enviado e recebido
package gemini

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Tipos de embedding - O Gemini gera vetores um pouco diferentes conforme o uso, o que melhora a busca:
//   - TipoDocumento: para os textos que ficam guardados no banco;
//   - TipoPergunta:  para a pergunta que o usuário faz
const (
	TipoDocumento = "RETRIEVAL_DOCUMENT"
	TipoPergunta  = "RETRIEVAL_QUERY"
)

// Cliente guarda os dados necessários para falar com o Gemini
type Cliente struct {
	BaseURL         string // endereço da API
	chave           string
	modeloEmbedding string
	modeloGeracao   string
	dimensoes       int
	http            *http.Client
}

// Novo cria um cliente do Gemini
func Novo(chave, modeloEmbedding, modeloGeracao string, dimensoes int) *Cliente {
	return &Cliente{
		BaseURL:         "https://generativelanguage.googleapis.com",
		chave:           chave,
		modeloEmbedding: modeloEmbedding,
		modeloGeracao:   modeloGeracao,
		dimensoes:       dimensoes,
		http:            &http.Client{Timeout: 60 * time.Second},
	}
}

// Formatos de mensagem (o jeito que a API do Gemini espera receber)

type parte struct {
	Text string `json:"text"`
}

type conteudo struct {
	Role  string  `json:"role,omitempty"`
	Parts []parte `json:"parts"`
}

type pedidoEmbedding struct {
	Model                string   `json:"model"`
	Content              conteudo `json:"content"`
	TaskType             string   `json:"taskType"`
	OutputDimensionality int      `json:"outputDimensionality"`
}

type respostaEmbedding struct {
	Embedding struct {
		Values []float32 `json:"values"`
	} `json:"embedding"`
}

type pedidoGeracao struct {
	SystemInstruction *conteudo  `json:"systemInstruction,omitempty"`
	Contents          []conteudo `json:"contents"`
}

type respostaGeracao struct {
	Candidates []struct {
		Content      conteudo `json:"content"`
		FinishReason string   `json:"finishReason"`
	} `json:"candidates"`
	PromptFeedback struct {
		BlockReason string `json:"blockReason"`
	} `json:"promptFeedback"`
}

// 1) Embedding
// ---------------------------------------------------------------------
// GerarEmbedding transforma um texto em um vetor de números. Textos com significado parecido geram vetores "próximos" um do outro,
// e é isso que permite a busca por significado no banco vetorial
func (c *Cliente) GerarEmbedding(ctx context.Context, texto, tipo string) ([]float32, error) {
	pedido := pedidoEmbedding{
		Model:                "models/" + c.modeloEmbedding,
		Content:              conteudo{Parts: []parte{{Text: texto}}},
		TaskType:             tipo,
		OutputDimensionality: c.dimensoes,
	}

	var resposta respostaEmbedding
	caminho := "/v1beta/models/" + c.modeloEmbedding + ":embedContent"
	if err := c.enviar(ctx, caminho, pedido, &resposta); err != nil {
		return nil, fmt.Errorf("gerando embedding: %w", err)
	}

	vetor := resposta.Embedding.Values
	if len(vetor) != c.dimensoes {
		return nil, fmt.Errorf("o vetor veio com %d números, mas o banco espera %d", len(vetor), c.dimensoes)
	}
	return vetor, nil
}

// 2) Geração de resposta
// ---------------------------------------------------------------------
// GerarResposta envia ao Gemini as instruções (como ele deve se comportar) e o prompt (contexto + pergunta), e devolve o texto da resposta
func (c *Cliente) GerarResposta(ctx context.Context, instrucoes, prompt string) (string, error) {
	pedido := pedidoGeracao{
		SystemInstruction: &conteudo{Parts: []parte{{Text: instrucoes}}},
		Contents:          []conteudo{{Role: "user", Parts: []parte{{Text: prompt}}}},
	}

	var resposta respostaGeracao
	caminho := "/v1beta/models/" + c.modeloGeracao + ":generateContent"
	if err := c.enviar(ctx, caminho, pedido, &resposta); err != nil {
		return "", fmt.Errorf("gerando resposta: %w", err)
	}

	// O Gemini pode devolver o texto dividido em várias partes: juntamos todas
	if len(resposta.Candidates) == 0 {
		if motivo := resposta.PromptFeedback.BlockReason; motivo != "" {
			return "", fmt.Errorf("o Gemini bloqueou o pedido (motivo: %s)", motivo)
		}
		return "", fmt.Errorf("o Gemini não devolveu nenhuma resposta")
	}
	var texto strings.Builder
	for _, p := range resposta.Candidates[0].Content.Parts {
		texto.WriteString(p.Text)
	}
	if strings.TrimSpace(texto.String()) == "" {
		return "", fmt.Errorf("o Gemini devolveu uma resposta vazia")
	}
	return strings.TrimSpace(texto.String()), nil
}

// Envio do pedido HTTP
// ---------------------------------------------------------------------
// enviar manda um pedido POST em JSON e lê a resposta JSON. Se o Gemini estiver ocupado ou o limite gratuito estourar
// (erros 429 e 503), espera um pouco e tenta de novo, até 4 vezes
func (c *Cliente) enviar(ctx context.Context, caminho string, corpo any, destino any) error {
	dados, err := json.Marshal(corpo)
	if err != nil {
		return err
	}

	var ultimoErro error
	for tentativa := 1; tentativa <= 4; tentativa++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+caminho, bytes.NewReader(dados))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("x-goog-api-key", c.chave) // aqui vai a chave do Gemini

		resp, err := c.http.Do(req)
		if err != nil {
			return fmt.Errorf("não consegui falar com o Gemini: %w", err)
		}
		texto, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		// Ocupado / limite estourado: espera e tenta de novo
		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode == http.StatusServiceUnavailable {
			ultimoErro = fmt.Errorf("o Gemini está ocupado ou o limite de uso foi atingido (código %d)", resp.StatusCode)
			select {
			case <-time.After(time.Duration(tentativa) * 2 * time.Second):
				continue
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		// Qualquer outro erro: mostra a mensagem que o Gemini mandou
		if resp.StatusCode >= 300 {
			return fmt.Errorf("o Gemini respondeu com erro %d: %s", resp.StatusCode, resumir(string(texto)))
		}

		return json.Unmarshal(texto, destino)
	}
	return ultimoErro
}

// resumir corta mensagens de erro muito longas
func resumir(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 300 {
		return s[:300] + "..."
	}
	return s
}
