// Pacote supabase - conversa com o banco de dados (Supabase + pgvector)
//
// O Supabase oferece uma "porta de entrada" web (chamada REST) para o PostgreSQL. Por ela conseguimos:
//   - guardar trechos com seus vetores;
//   - chamar a função buscar_trechos (criada em sql/schema.sql), que faz a busca por similaridade dentro do banco com o pgvector;
//   - apagar os trechos de um arquivo (para poder carregá-lo de novo)
package supabase

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Trecho é um pedaço de texto guardado no banco. Quando vem de uma busca, também traz a similaridade com a pergunta
type Trecho struct {
	ID           int64   `json:"id"`
	Materia      string  `json:"materia"`
	Arquivo      string  `json:"arquivo"`
	Conteudo     string  `json:"conteudo"`
	Similaridade float64 `json:"similaridade"`
}

// Cliente guarda os dados para falar com o Supabase
type Cliente struct {
	BaseURL string // endereço do projeto
	chave   string
	http    *http.Client
}

// Novo cria um cliente do Supabase
func Novo(url, chave string) *Cliente {
	return &Cliente{
		BaseURL: url,
		chave:   chave,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
}

// BuscarTrechos é a Busca Vetorial
// Enviamos o vetor da pergunta, e o banco devolve os "qtd" trechos cujos vetores estão mais próximos dele, ou seja, os de significado mais parecido. A comparação acontece dentro do PostgreSQL, na função buscar_trechos
func (c *Cliente) BuscarTrechos(ctx context.Context, vetor []float32, qtd int) ([]Trecho, error) {
	corpo := map[string]any{
		"query_embedding": vetor,
		"qtd":             qtd,
	}

	var trechos []Trecho
	if err := c.chamar(ctx, http.MethodPost, "/rest/v1/rpc/buscar_trechos", corpo, &trechos); err != nil {
		return nil, fmt.Errorf("buscando trechos no banco: %w", err)
	}
	return trechos, nil
}

// InserirTrecho guarda um trecho de texto junto com o seu vetor
func (c *Cliente) InserirTrecho(ctx context.Context, materia, arquivo string, ordem int, texto string, vetor []float32) error {
	linha := map[string]any{
		"materia":   materia,
		"arquivo":   arquivo,
		"ordem":     ordem,
		"conteudo":  texto,
		"embedding": vetor,
	}
	if err := c.chamar(ctx, http.MethodPost, "/rest/v1/trechos", linha, nil); err != nil {
		return fmt.Errorf("guardando trecho no banco: %w", err)
	}
	return nil
}

// ApagarArquivo remove do banco todos os trechos de um arquivo. É usado antes de recarregar um material, para não ficar duplicado
func (c *Cliente) ApagarArquivo(ctx context.Context, arquivo string) error {
	caminho := "/rest/v1/trechos?arquivo=eq." + url.PathEscape(arquivo)
	if err := c.chamar(ctx, http.MethodDelete, caminho, nil, nil); err != nil {
		return fmt.Errorf("apagando trechos antigos: %w", err)
	}
	return nil
}

// chamar envia um pedido HTTP ao Supabase e, se destino não for nulo, lê a resposta JSON dentro dele
func (c *Cliente) chamar(ctx context.Context, metodo, caminho string, corpo any, destino any) error {
	var entrada io.Reader
	if corpo != nil {
		dados, err := json.Marshal(corpo)
		if err != nil {
			return err
		}
		entrada = bytes.NewReader(dados)
	}

	req, err := http.NewRequestWithContext(ctx, metodo, c.BaseURL+caminho, entrada)
	if err != nil {
		return err
	}

	// A chave vai no cabeçalho "apikey". Chaves antigas do Supabase (que começam com "eyJ") também precisam ir no cabeçalho "Authorization"
	req.Header.Set("apikey", c.chave)
	if strings.HasPrefix(c.chave, "eyJ") {
		req.Header.Set("Authorization", "Bearer "+c.chave)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Prefer", "return=minimal") // não precisamos de volta o que foi gravado

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("não consegui falar com o Supabase: %w", err)
	}
	defer resp.Body.Close()
	texto, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 300 {
		dica := ""
		if resp.StatusCode == http.StatusNotFound {
			dica = " (você já rodou o arquivo sql/banco.sql no SQL Editor do Supabase?)"
		}
		return fmt.Errorf("o Supabase respondeu com erro %d: %s%s", resp.StatusCode, resumir(string(texto)), dica)
	}

	if destino != nil {
		return json.Unmarshal(texto, destino)
	}
	return nil
}

// resumir corta mensagens de erro muito longas
func resumir(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 300 {
		return s[:300] + "..."
	}
	return s
}
