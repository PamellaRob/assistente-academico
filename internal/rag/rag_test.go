package rag

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"assistente-academico/internal/gemini"
	"assistente-academico/internal/supabase"
)

// montarRAG cria um RAG de mentira: o "Gemini" e o "Supabase" são servidores de teste, então este teste roda sem internet e sem gastar nada
func montarRAG(t *testing.T, similaridade float64) (*RAG, *int) {
	return montarRAGComResposta(t, similaridade, "Resposta de teste.")
}

// montarRAGComResposta é igual ao anterior, mas permite escolher o que o "Gemini" responde
func montarRAGComResposta(t *testing.T, similaridade float64, textoResposta string) (*RAG, *int) {
	t.Helper()
	chamadasGeracao := 0

	fakeGemini := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, ":embedContent"):
			w.Write([]byte(`{"embedding":{"values":[0.1,0.2,0.3]}}`))
		case strings.HasSuffix(r.URL.Path, ":generateContent"):
			chamadasGeracao++
			w.Write([]byte(`{"candidates":[{"content":{"parts":[{"text":"` + textoResposta + `"}]}}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(fakeGemini.Close)

	fakeBanco := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rest/v1/rpc/buscar_trechos" {
			http.NotFound(w, r)
			return
		}
		corpo := fmt.Sprintf(`[{"id":1,"materia":"Banco de Dados","arquivo":"a.md","conteudo":"Texto do trecho","similaridade":%.4f}]`, similaridade)
		w.Write([]byte(corpo))
	}))
	t.Cleanup(fakeBanco.Close)

	g := gemini.Novo("chave", "modelo-emb", "modelo-ger", 3)
	g.BaseURL = fakeGemini.URL
	b := supabase.Novo(fakeBanco.URL, "chave")

	return &RAG{Gemini: g, Banco: b, QtdTrechos: 3, LimiteSimilaridade: 0.55}, &chamadasGeracao
}

func TestPerguntarComContextoRelevante(t *testing.T) {
	r, chamadas := montarRAG(t, 0.80)

	res, err := r.Perguntar(context.Background(), "o que é um embedding?")
	if err != nil {
		t.Fatal(err)
	}
	if !res.EncontrouContexto || res.Resposta != "Resposta de teste." {
		t.Errorf("resultado inesperado: %+v", res)
	}
	if *chamadas != 1 {
		t.Errorf("o Gemini deveria ter sido chamado 1 vez, foi %d", *chamadas)
	}
	if len(res.Trechos) != 1 {
		t.Errorf("deveria devolver 1 trecho, devolveu %d", len(res.Trechos))
	}
}

func TestPerguntarSemContextoNaoChamaOGemini(t *testing.T) {
	r, chamadas := montarRAG(t, 0.20)

	res, err := r.Perguntar(context.Background(), "qual a capital da França?")
	if err != nil {
		t.Fatal(err)
	}
	if res.EncontrouContexto || res.Resposta != mensagemSemContexto {
		t.Errorf("deveria responder que não há informação: %+v", res)
	}
	if *chamadas != 0 {
		t.Errorf("o Gemini NÃO deveria ser chamado, mas foi %d vez(es)", *chamadas)
	}
}

// Se o Gemini disser que o contexto não tem a resposta, o resultado NÃO deve ser marcado como "baseado nos materiais"
func TestPerguntarGeminiSemInformacao(t *testing.T) {
	r, _ := montarRAGComResposta(t, 0.80, "SEM_INFORMACAO")

	res, err := r.Perguntar(context.Background(), "pergunta vaga")
	if err != nil {
		t.Fatal(err)
	}
	if res.EncontrouContexto || res.Resposta != mensagemSemContexto {
		t.Errorf("deveria tratar como sem informação: %+v", res)
	}
}
