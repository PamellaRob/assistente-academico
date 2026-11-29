// Pacote configuracao - lê as configurações do projeto (chaves, endereços etc.)
package configuracao

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

// Dimensoes é o tamanho do vetor de cada embedding
// Precisa ser igual ao número usado na tabela do banco (sql/banco.sql)
const Dimensoes = 768

// Config reúne tudo o que o programa precisa para funcionar
type Config struct {
	SupabaseURL string // endereço do projeto no Supabase
	SupabaseKey string // chave secreta do Supabase
	GeminiKey   string // chave da API do Gemini

	ModeloEmbedding string // modelo que transforma texto em vetor
	ModeloGeracao   string // modelo que escreve a resposta final

	QtdTrechos         int     // quantos trechos buscar no banco
	LimiteSimilaridade float64 // similaridade mínima para considerar um trecho útil
	Porta              string  // porta do site
}

// Carregar lê o arquivo .env e monta a configuração
// Devolve erro se faltar alguma informação obrigatória
func Carregar() (*Config, error) {
	lerArquivoEnv(".env")

	cfg := &Config{
		SupabaseURL:        strings.TrimRight(os.Getenv("SUPABASE_URL"), "/"),
		SupabaseKey:        os.Getenv("SUPABASE_KEY"),
		GeminiKey:          os.Getenv("GEMINI_API_KEY"),
		ModeloEmbedding:    valorOuPadrao("GEMINI_MODELO_EMBEDDING", "gemini-embedding-001"),
		ModeloGeracao:      valorOuPadrao("GEMINI_MODELO_GERACAO", "gemini-3.5-flash-lite"),
		QtdTrechos:         inteiroOuPadrao("QTD_TRECHOS", 3),
		LimiteSimilaridade: decimalOuPadrao("LIMITE_SIMILARIDADE", 0.55),
		Porta:              valorOuPadrao("PORTA", "8080"),
	}

	// Confere se o que é obrigatório foi preenchido
	var faltando []string
	if cfg.SupabaseURL == "" {
		faltando = append(faltando, "SUPABASE_URL")
	}
	if cfg.SupabaseKey == "" {
		faltando = append(faltando, "SUPABASE_KEY")
	}
	if cfg.GeminiKey == "" {
		faltando = append(faltando, "GEMINI_API_KEY")
	}
	if len(faltando) > 0 {
		return nil, fmt.Errorf("faltam configurações no arquivo .env: %s (veja o .env.example)",
			strings.Join(faltando, ", "))
	}
	return cfg, nil
}

// lerArquivoEnv lê um arquivo de linhas "CHAVE=valor" e coloca cada uma como variável de ambiente. Se o arquivo não existir, não faz nada
func lerArquivoEnv(caminho string) {
	arquivo, err := os.Open(caminho)
	if err != nil {
		return
	}
	defer arquivo.Close()

	leitor := bufio.NewScanner(arquivo)
	for leitor.Scan() {
		linha := strings.TrimSpace(leitor.Text())

		// Ignora linhas vazias e comentários (que começam com #)
		if linha == "" || strings.HasPrefix(linha, "#") {
			continue
		}

		// Separa "CHAVE=valor" no primeiro sinal de "="
		chave, valor, achou := strings.Cut(linha, "=")
		if !achou {
			continue
		}
		chave = strings.TrimSpace(chave)
		valor = strings.Trim(strings.TrimSpace(valor), `"'`)

		// Só define se a variável ainda não existir no sistema
		if os.Getenv(chave) == "" {
			os.Setenv(chave, valor)
		}
	}

	// Confere se a leitura do arquivo terminou sem problemas
	if err := leitor.Err(); err != nil {
		log.Printf("Aviso: houve um problema ao ler o arquivo .env: %v", err)
	}
}

func valorOuPadrao(chave, padrao string) string {
	if v := os.Getenv(chave); v != "" {
		return v
	}
	return padrao
}

func inteiroOuPadrao(chave string, padrao int) int {
	if n, err := strconv.Atoi(os.Getenv(chave)); err == nil {
		return n
	}
	return padrao
}

func decimalOuPadrao(chave string, padrao float64) float64 {
	if n, err := strconv.ParseFloat(os.Getenv(chave), 64); err == nil {
		return n
	}
	return padrao
}
