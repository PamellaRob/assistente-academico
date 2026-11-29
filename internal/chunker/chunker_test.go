package chunker

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestDividirNaoPassaDoTamanhoMaximo(t *testing.T) {
	texto := "# Banco vetorial\n\n" + strings.Repeat("Texto de um parágrafo comprido. ", 40) +
		"\n\nSegundo parágrafo curto.\n\nTerceiro parágrafo curto."

	trechos := Dividir(texto, 300)
	if len(trechos) < 2 {
		t.Fatalf("esperava vários trechos, veio %d", len(trechos))
	}
	for i, tr := range trechos {
		// margem para o prefixo "Assunto: ..." e para a sobreposição
		if utf8.RuneCountInString(tr) > 300+60+100 {
			t.Errorf("trecho %d grande demais: %d caracteres", i, utf8.RuneCountInString(tr))
		}
	}
}

func TestDividirGuardaOTitulo(t *testing.T) {
	texto := "# RAG\n\nParágrafo A.\n\n" + strings.Repeat("palavra ", 80) + "\n\nParágrafo final."
	trechos := Dividir(texto, 200)

	for i, tr := range trechos {
		if !strings.Contains(tr, "RAG") {
			t.Errorf("trecho %d perdeu o título: %q", i, tr)
		}
	}
}

func TestDividirTextoVazio(t *testing.T) {
	if got := Dividir("   \n\n  ", 500); len(got) != 0 {
		t.Errorf("texto vazio deveria dar zero trechos, deu %d", len(got))
	}
}
