// Pacote chunker - divide textos grandes em pedaços menores ("chunks")
package chunker

import (
	"strings"
	"unicode/utf8"
)

// Dividir quebra o texto em trechos de, no máximo, "tamanhoMax" caracteres
//
// Regras simples:
//   - respeita os parágrafos (separados por linha em branco);
//   - junta parágrafos curtos até chegar perto do tamanho máximo;
//   - repete o último parágrafo no começo do trecho seguinte (se for curto), para não perder o fio da conversa entre um trecho e outro;
//   - guarda o último título (linha que começa com "#") e coloca no começo  de cada trecho, para o trecho sempre dizer de qual assunto ele fala
func Dividir(texto string, tamanhoMax int) []string {
	texto = strings.ReplaceAll(texto, "\r\n", "\n")
	paragrafos := separarParagrafos(texto, tamanhoMax)

	var trechos []string
	var atual []string // parágrafos do trecho que está sendo montado
	tamanhoAtual := 0
	tituloAtual := ""     // último título encontrado no texto
	tituloDoTrecho := ""  // título que vale para o trecho em montagem
	ultimoParagrafo := "" // usado para a sobreposição entre trechos

	// fecha o trecho em montagem e o adiciona na lista
	fechar := func() {
		if len(atual) == 0 {
			return
		}
		corpo := strings.Join(atual, "\n\n")
		if tituloDoTrecho != "" && !strings.HasPrefix(atual[0], "#") {
			corpo = "Assunto: " + tituloDoTrecho + "\n" + corpo
		}
		trechos = append(trechos, corpo)
	}

	for _, p := range paragrafos {
		if strings.HasPrefix(p, "#") {
			tituloAtual = strings.TrimSpace(strings.TrimLeft(p, "#"))
		}

		tamanhoP := utf8.RuneCountInString(p)

		// Se não cabe mais neste trecho, fecha ele e começa um novo
		if len(atual) > 0 && tamanhoAtual+tamanhoP > tamanhoMax {
			fechar()
			atual = nil
			tamanhoAtual = 0

			// Sobreposição: começa o novo trecho repetindo o último parágrafo, se ele for curto e não for um título
			if ultimoParagrafo != "" && !strings.HasPrefix(ultimoParagrafo, "#") &&
				utf8.RuneCountInString(ultimoParagrafo) <= tamanhoMax/3 {
				atual = append(atual, ultimoParagrafo)
				tamanhoAtual = utf8.RuneCountInString(ultimoParagrafo)
			}
		}

		if len(atual) == 0 {
			tituloDoTrecho = tituloAtual
		}
		atual = append(atual, p)
		tamanhoAtual += tamanhoP
		ultimoParagrafo = p
	}
	fechar()

	return trechos
}

// separarParagrafos divide o texto em parágrafos e garante que nenhum deles passe do tamanho máximo (parágrafos gigantes são cortados por palavras)
func separarParagrafos(texto string, tamanhoMax int) []string {
	var resultado []string
	for _, bloco := range strings.Split(texto, "\n\n") {
		bloco = strings.TrimSpace(bloco)
		if bloco == "" {
			continue
		}
		if utf8.RuneCountInString(bloco) <= tamanhoMax {
			resultado = append(resultado, bloco)
			continue
		}
		resultado = append(resultado, cortarPorPalavras(bloco, tamanhoMax)...)
	}
	return resultado
}

// cortarPorPalavras corta um texto longo em pedaços sem quebrar palavras no meio
func cortarPorPalavras(texto string, tamanhoMax int) []string {
	var pedacos []string
	var atual strings.Builder
	for _, palavra := range strings.Fields(texto) {
		if atual.Len() > 0 && utf8.RuneCountInString(atual.String())+1+utf8.RuneCountInString(palavra) > tamanhoMax {
			pedacos = append(pedacos, atual.String())
			atual.Reset()
		}
		if atual.Len() > 0 {
			atual.WriteString(" ")
		}
		atual.WriteString(palavra)
	}
	if atual.Len() > 0 {
		pedacos = append(pedacos, atual.String())
	}
	return pedacos
}
