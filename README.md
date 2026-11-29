# Assistente Acadêmico: busca vetorial + RAG

Aplicação que responde perguntas sobre os **materiais de estudo** (resumos e slides das matérias) usando **banco de dados vetorial** e **RAG** (Geração Aumentada por Recuperação).

Trabalho de composição da 3ª nota da disciplina **Projeto de Banco de Dados**.

**Vídeo demonstrativo:** _(cole aqui o link do vídeo)_

---

## O problema que o projeto resolve

Na hora de estudar, é comum ter muitos slides e resumos e não lembrar em qual arquivo está cada assunto. Procurar por palavra exata não resolve: a pergunta pode usar palavras diferentes das que estão no material.

O Assistente Acadêmico permite **perguntar em linguagem natural** e receber uma resposta escrita pela IA **com base nos seus próprios materiais**, mostrando de quais trechos a resposta veio.

---

## Como funciona (o fluxo RAG)

```
Pergunta do usuário
      │
      ▼
1. EMBEDDING        O Gemini transforma a pergunta em um vetor de 768 números
      │
      ▼
2. BUSCA VETORIAL   O Supabase (PostgreSQL + pgvector) devolve os trechos
      │             cujos vetores estão mais próximos do vetor da pergunta
      ▼
3. CONTEXTO         Os trechos encontrados são organizados em um prompt
      │
      ▼
4. GERAÇÃO          O Gemini escreve a resposta usando SÓ esse contexto
      │
      ▼
Resposta + trechos usados (mostrados na tela)
```

Para evitar respostas inventadas, existem duas travas:

- Se nenhum trecho for parecido o bastante com a pergunta (similaridade abaixo do mínimo), o Gemini **não é chamado** e o sistema avisa que não há informação suficiente.
- Se os trechos forem parecidos, mas não responderem à pergunta, o Gemini é instruído a avisar isso, e a página mostra o aviso em vez de uma resposta inventada.

### Como os materiais entram no banco

```
Arquivos .md / .txt ──► programa Go (cmd/ingest) ──┐
                                                   ├─► divide em trechos ─► embedding ─► Supabase
PDFs ──► fluxo do n8n (n8n/workflow-carga-pdf.json)┘
```

---

## Tecnologias

| Parte | Tecnologia |
|---|---|
| Linguagem | **Go** (somente biblioteca padrão, sem dependências externas) |
| Banco vetorial | **Supabase** (PostgreSQL) com a extensão **pgvector** |
| Embeddings | **Gemini API**, modelo `gemini-embedding-001` (vetores de 768 dimensões) |
| Geração de respostas | **Gemini API**, modelo `gemini-3.5-flash-lite` |
| Interface | Página web (HTML, CSS e JavaScript) servida pelo próprio programa Go, com tema escuro e claro |
| Automação (bônus) | **n8n**, fluxo que carrega PDFs no banco vetorial |

---

## Estrutura do projeto

```
assistente-academico/
├── cmd/
│   ├── servidor/main.go    # servidor web: página + API de perguntas
│   └── ingest/main.go      # carrega os materiais (.md/.txt) no banco
├── internal/
│   ├── configuracao/       # lê o arquivo .env
│   ├── gemini/             # embeddings e geração de respostas (API do Gemini)
│   ├── supabase/           # busca vetorial e gravação no banco
│   ├── chunker/            # divide textos em trechos
│   └── rag/                # o fluxo RAG completo
├── web/index.html          # interface do usuário (estrutura e lógica)
├── web/estilo.css          # visual da interface (cores e layout)
├── sql/banco.sql           # tabela, índice e função de busca do banco
├── n8n/workflow-carga-pdf.json   # fluxo do n8n (carga de PDFs)
├── materiais/              # seus resumos e slides (exemplos incluídos)
├── .env.example            # modelo das chaves de acesso
└── README.md
```

---

## Como executar

### 1. Pré-requisitos

- **Go 1.21 ou mais novo**: https://go.dev/dl/ (confira com `go version`)
- Conta gratuita no **Supabase**: https://supabase.com
- Chave gratuita do **Gemini** no Google AI Studio: https://aistudio.google.com/apikey

### 2. Preparar o banco (Supabase)

1. Crie um projeto no Supabase.
2. Abra **SQL Editor > New query**, cole todo o conteúdo de `sql/banco.sql` e clique em **Run**.
   Isso cria a extensão pgvector, a tabela `trechos` e a função `buscar_trechos`.
3. Em **Project Settings > API**, copie o **Project URL** e a chave **secret**.

### 3. Configurar as chaves

Copie o arquivo de modelo (o novo arquivo precisa se chamar exatamente `.env`, com o ponto na frente):

```bash
# Windows (PowerShell)
copy .env.example .env

# Mac / Linux
cp .env.example .env
```

Abra o arquivo `.env` e preencha `SUPABASE_URL`, `SUPABASE_KEY` (chave *secret*) e `GEMINI_API_KEY`.

> O arquivo `.env` já está no `.gitignore`: **nunca** suba suas chaves para o GitHub.

### 4. Carregar os materiais no banco

Coloque seus resumos e slides (em `.md` ou `.txt`) dentro da pasta `materiais/`, **uma subpasta por matéria**:

```
materiais/
  Projeto de Banco de Dados/
    normalizacao.md
  Estrutura de Dados/
    pilhas-e-filas.txt
```

Depois rode:

```bash
go run ./cmd/ingest
```

O programa divide cada arquivo em trechos, gera o embedding de cada um e guarda no Supabase. Pode rodar de novo sempre que mudar um material (os trechos antigos daquele arquivo são substituídos).

### 5. Ligar o assistente

```bash
go run ./cmd/servidor
```

Abra **http://localhost:8080** no navegador e faça perguntas.

### 6. Rodar os testes (opcional)

```bash
go test ./...
```

---

## Carregando PDFs com o n8n (bônus)

PDFs entram no banco por um fluxo do **n8n**, que faz o mesmo trabalho do programa `ingest`, mas de forma automatizada:

```
Webhook (recebe o PDF) → Extrai o texto → Divide em trechos
     → Gemini (embedding de cada trecho) → Supabase (grava) → Resumo
```

**Como usar:**

1. Abra o n8n (por exemplo, `npx n8n` ou Docker) e importe `n8n/workflow-carga-pdf.json` (menu **Import from File**).
2. Nos nós **Gerar embedding (Gemini)** e **Guardar no Supabase**, troque os textos `COLE_AQUI...` e `SEU-PROJETO` pelas suas chaves e pelo endereço do seu projeto.
3. No n8n, clique em **Execute workflow** (o fluxo fica esperando um envio) e, em seguida, envie um PDF para a *Test URL* do nó **Receber PDF**. No Windows, use `curl.exe`:

```bash
curl.exe -X POST "URL_DO_WEBHOOK" -F "arquivo=@meu-slide.pdf" -F "materia=Estrutura de Dados"
```

   Dica: dê ao PDF um nome claro (por exemplo, `ciencia-de-dados-estatistica.pdf`), pois é o nome que aparece nos trechos recuperados.

4. Pronto: o conteúdo do PDF já pode ser consultado na página do assistente.

> Os trechos de PDF não são substituídos automaticamente se você enviar o mesmo arquivo duas vezes. PDFs escaneados (só imagem) não têm texto para extrair.

---

## Roteiro sugerido para o vídeo demonstrativo

1. Apresentar o projeto e a ideia (30 s).
2. Mostrar o banco no Supabase: tabela `trechos` com a coluna `embedding`.
3. Rodar `go run ./cmd/ingest` e mostrar os materiais sendo carregados.
4. (Bônus) Mostrar o fluxo do n8n e enviar um PDF.
5. Abrir a página e fazer uma pergunta que existe nos materiais: mostrar a resposta **e os trechos recuperados com a similaridade**.
6. Mostrar o terminal do servidor com as 4 etapas do RAG (embedding, busca, contexto, geração).
7. Fazer uma pergunta **fora da base** e mostrar que o sistema avisa que não há informação suficiente.

---

## Ajustes opcionais

Para mudar estes valores, acrescente a linha correspondente ao seu arquivo `.env` (por exemplo, `LIMITE_SIMILARIDADE=0.6`). Sem elas, valem os valores padrão.

| Variável (`.env`) | Para que serve | Padrão |
|---|---|---|
| `QTD_TRECHOS` | quantos trechos a busca devolve | `3` |
| `LIMITE_SIMILARIDADE` | abaixo desse valor, o sistema diz que não encontrou nada | `0.55` |
| `GEMINI_MODELO_GERACAO` | modelo que escreve a resposta | `gemini-3.5-flash-lite` |

Se o assistente estiver recusando perguntas que deveria responder, diminua `LIMITE_SIMILARIDADE`; se estiver respondendo coisas fora do assunto, aumente.