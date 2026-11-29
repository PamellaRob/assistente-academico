# RAG: Geração Aumentada por Recuperação

Material de exemplo. Troque estes arquivos pelos seus resumos e slides reais.

## O que é RAG

RAG significa Retrieval-Augmented Generation, ou Geração Aumentada por Recuperação. É uma técnica em que, antes de responder, o sistema busca informações relevantes em uma base de conhecimento e entrega esses trechos ao modelo de linguagem como contexto. A resposta passa a se basear nos dados da própria base, e não apenas no que o modelo aprendeu no treinamento.

## As etapas do RAG

O fluxo tem quatro etapas. Primeiro, a pergunta do usuário é transformada em um embedding. Segundo, o banco vetorial recupera os trechos mais parecidos com a pergunta (retrieval). Terceiro, esses trechos são organizados em um contexto e unidos à pergunta em um prompt (augmented). Quarto, o modelo de linguagem escreve a resposta usando esse contexto (generation).

## Por que usar RAG

O RAG reduz respostas inventadas, as chamadas alucinações, porque o modelo é instruído a responder apenas com o contexto recebido. Também permite usar informações privadas ou atuais, como materiais de uma faculdade, sem precisar treinar um novo modelo. Quando o contexto não tem a resposta, o sistema pode avisar que não há informação suficiente.

## Chunking

Chunking é a divisão de textos longos em pedaços menores antes de gerar os embeddings. Pedaços pequenos têm um assunto só, então o vetor representa melhor o significado e a busca encontra o trecho certo. Uma boa prática é manter uma pequena sobreposição entre trechos vizinhos para não perder o contexto.

## Diferença entre RAG e perguntar direto a uma IA

Um chatbot que consulta diretamente um modelo de IA responde com o que ele memorizou e pode errar ou inventar. No RAG, a resposta é construída com trechos recuperados do banco vetorial, e é possível mostrar de quais trechos ela veio, o que torna o resultado verificável.
