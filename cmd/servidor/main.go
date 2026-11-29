// Programa server - o site do Assistente Acadêmico
// Ele mostra a página web e recebe as perguntas da página em /api/perguntar e roda o fluxo RAG
// Para ligar:  go run ./cmd/servidor
package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"assistente-academico/internal/configuracao"
	"assistente-academico/internal/gemini"
	"assistente-academico/internal/rag"
	"assistente-academico/internal/supabase"
)

// pedido é o que a página web envia: apenas a pergunta
type pedido struct {
	Pergunta string `json:"pergunta"`
}

func main() {
	// 1) Lê as configurações do arquivo .env
	cfg, err := configuracao.Carregar()
	if err != nil {
		log.Fatal(err)
	}

	// 2) Monta as peças do RAG: Gemini (embeddings e respostas) + Supabase (banco vetorial)
	fluxo := &rag.RAG{
		Gemini:             gemini.Novo(cfg.GeminiKey, cfg.ModeloEmbedding, cfg.ModeloGeracao, configuracao.Dimensoes),
		Banco:              supabase.Novo(cfg.SupabaseURL, cfg.SupabaseKey),
		QtdTrechos:         cfg.QtdTrechos,
		LimiteSimilaridade: cfg.LimiteSimilaridade,
	}

	// 3) Define os endereços do site
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir("web"))) // a página (HTML)
	mux.HandleFunc("/api/perguntar", func(w http.ResponseWriter, r *http.Request) {
		tratarPergunta(w, r, fluxo)
	})

	log.Printf("Assistente Acadêmico no ar: http://localhost:%s", cfg.Porta)
	log.Fatal(http.ListenAndServe(":"+cfg.Porta, mux))
}

// tratarPergunta recebe uma pergunta da página, roda o RAG e devolve o resultado em JSON
func tratarPergunta(w http.ResponseWriter, r *http.Request, fluxo *rag.RAG) {
	if r.Method != http.MethodPost {
		responderErro(w, http.StatusMethodNotAllowed, "use o método POST")
		return
	}

	// Lê a pergunta (com um limite de tamanho, por segurança)
	var p pedido
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		responderErro(w, http.StatusBadRequest, "pedido inválido")
		return
	}
	p.Pergunta = strings.TrimSpace(p.Pergunta)
	if p.Pergunta == "" {
		responderErro(w, http.StatusBadRequest, "escreva uma pergunta")
		return
	}
	if utf8.RuneCountInString(p.Pergunta) > 500 {
		responderErro(w, http.StatusBadRequest, "a pergunta pode ter no máximo 500 caracteres")
		return
	}

	log.Printf("Pergunta recebida: %q", p.Pergunta)

	// Roda o fluxo RAG com no máximo 90 segundos de espera
	ctx, cancelar := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancelar()

	resultado, err := fluxo.Perguntar(ctx, p.Pergunta)
	if err != nil {
		log.Printf("Erro: %v", err)
		responderErro(w, http.StatusBadGateway, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(resultado)
}

// responderErro devolve uma mensagem de erro em JSON
func responderErro(w http.ResponseWriter, status int, mensagem string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"erro": mensagem})
}
