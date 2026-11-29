# Bancos de dados vetoriais

Material de exemplo. Troque estes arquivos pelos seus resumos e slides reais.

## O que é um embedding

Um embedding é uma lista de números que representa o significado de um texto. Um modelo de IA lê o texto e devolve esse vetor. Textos com significado parecido geram vetores próximos, mesmo que usem palavras diferentes. Por exemplo, "renovar inscrição" e "renovação de matrícula" ficam perto um do outro.

## O que é um banco de dados vetorial

Um banco de dados vetorial guarda embeddings e permite buscar por similaridade. Em vez de procurar a palavra exata, como faz um banco tradicional com LIKE, ele procura os vetores mais próximos do vetor da pergunta. Isso é chamado de busca semântica.

## pgvector

O pgvector é uma extensão do PostgreSQL que adiciona o tipo vector e operadores para comparar vetores. O operador <=> calcula a distância de cosseno entre dois vetores: quanto menor a distância, mais parecidos são os textos. A similaridade pode ser calculada como 1 menos a distância.

## Busca por palavra-chave versus busca semântica

A busca por palavra-chave só encontra textos que contêm exatamente os termos pesquisados. A busca semântica encontra textos pelo significado, então funciona mesmo quando a pergunta usa palavras diferentes das que aparecem no documento.

## Índices vetoriais

Para acelerar buscas em muitos vetores, usamos índices como o HNSW. Ele funciona como o índice de um livro: evita comparar a pergunta com todos os vetores, e encontra os vizinhos mais próximos de forma aproximada e rápida.
