// Programa ingest - carrega os materiais de estudo no banco vetorial
// PDFs não são lidos por este programa. Eles entram pelo fluxo do n8n (pasta "n8n"), que extrai o texto do PDF e guarda no mesmo banco
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"assistente-academico/internal/chunker"
	"assistente-academico/internal/configuracao"
	"assistente-academico/internal/gemini"
	"assistente-academico/internal/supabase"
)

// Tamanho máximo de cada trecho em caracteres
const tamanhoTrecho = 600

func main() {
	// Pasta dos materiais
	pasta := "materiais"
	if len(os.Args) > 1 {
		pasta = os.Args[1]
	}

	cfg, err := configuracao.Carregar()
	if err != nil {
		log.Fatal(err)
	}
	ia := gemini.Novo(cfg.GeminiKey, cfg.ModeloEmbedding, cfg.ModeloGeracao, configuracao.Dimensoes)
	banco := supabase.Novo(cfg.SupabaseURL, cfg.SupabaseKey)
	ctx := context.Background()

	totalArquivos, totalTrechos := 0, 0

	// Percorre a pasta de materiais, arquivo por arquivo
	err = filepath.WalkDir(pasta, func(caminho string, entrada os.DirEntry, erro error) error {
		if erro != nil {
			return erro
		}
		if entrada.IsDir() {
			return nil
		}

		extensao := strings.ToLower(filepath.Ext(caminho))
		if extensao == ".pdf" {
			fmt.Printf("- Pulando %s: PDFs entram pelo fluxo do n8n (veja o README).\n", caminho)
			return nil
		}
		if extensao != ".md" && extensao != ".txt" {
			return nil // ignora outros tipos de arquivo
		}

		// Nome do arquivo (relativo à pasta) e matéria (nome da subpasta)
		relativo, _ := filepath.Rel(pasta, caminho)
		relativo = filepath.ToSlash(relativo)
		materia := "Geral"
		if pasta2 := filepath.Dir(relativo); pasta2 != "." {
			materia = strings.Split(pasta2, "/")[0]
		}

		n, err := carregarArquivo(ctx, ia, banco, caminho, relativo, materia)
		if err != nil {
			return fmt.Errorf("%s: %w", relativo, err)
		}
		totalArquivos++
		totalTrechos += n
		return nil
	})
	if err != nil {
		log.Fatalf("Erro: %v", err)
	}

	fmt.Printf("\nPronto! %d arquivo(s), %d trecho(s) guardados no banco vetorial.\n", totalArquivos, totalTrechos)
}

// carregarArquivo lê um arquivo, divide em trechos e guarda cada um no banco
// Devolve quantos trechos foram guardados
func carregarArquivo(ctx context.Context, ia *gemini.Cliente, banco *supabase.Cliente, caminho, nome, materia string) (int, error) {
	conteudo, err := os.ReadFile(caminho)
	if err != nil {
		return 0, err
	}

	// 1) Divide o texto em trechos pequenos
	trechos := chunker.Dividir(string(conteudo), tamanhoTrecho)
	fmt.Printf("- %s (matéria: %s): %d trecho(s)\n", nome, materia, len(trechos))

	// 2) Apaga o que já existia desse arquivo para não duplicar
	if err := banco.ApagarArquivo(ctx, nome); err != nil {
		return 0, err
	}

	// 3) Para cada trecho gera o embedding e guarda no banco
	for i, texto := range trechos {
		vetor, err := ia.GerarEmbedding(ctx, texto, gemini.TipoDocumento)
		if err != nil {
			return i, err
		}
		if err := banco.InserirTrecho(ctx, materia, nome, i, texto, vetor); err != nil {
			return i, err
		}

		// Pausa para respeitar o limite de uso gratuito do Gemini
		time.Sleep(600 * time.Millisecond)
	}
	return len(trechos), nil
}
