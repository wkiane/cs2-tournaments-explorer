# Backlog do chat com IA

Pendências levantadas nas revisões das features de chat, conversas salvas e rate limit.

## Próximas features

1. **Streaming das respostas (SSE).** Hoje a resposta aparece inteira no fim, depois de 3 a 20 s. Mostrar o texto e as ferramentas chamadas à medida que chegam.
   Estimativa: 1 a 2 h (contrato, backend, frontend). Mexe em `POST /conversations/:id/messages`.

2. **Login ou separação de conversas por usuário.** Hoje todas as conversas aparecem para quem abre o app (uso local).
   Por que importa: é obrigatório antes de publicar. Opções: login de verdade, ou um id anônimo por navegador (cookie) como passo menor.

3. **Usar a chave do próprio usuário (BYOK).** Se o item 2 entrar, rever o rate limit: quem usa a própria chave provavelmente não deve contar no teto global de 1000/dia.

4. **Ferramenta de estatística agregada.** Vitórias e derrotas por equipe e evento, aproveitamento por mapa, mapas mais jogados.
   Motivo: as 4 falhas do baseline do `make eval` (`navi-campanha`, `furia-mapas-vencidos`, `navi-mirage`, `mapa-mais-jogado`) são de contagem. Hoje o agente tem que somar a partir de listas de partidas, e erra.
   Meta: rodar `make eval` antes e depois. Passar de 18/22 e ver a categoria `estatistica` (hoje 2/5) subir.
   Eval pausado por enquanto. Este é o ponto de retomada.

## Antes do deploy

1. **Proxy/TrustProxy.** Seguir a nota do README (TrustProxy, `TrustProxyConfig.Proxies`, `ProxyHeader` sobrescrito pelo proxy e `EnableIPValidation`). Sem isso, todos os visitantes dividem um limite por IP só. O comentário em `backend/internal/middleware/rate_limit.go` (linhas 66 a 70) cita só `TrustProxy` e precisa ser atualizado.

2. **Paginação da sidebar.** Hoje `GET /conversations` devolve no máximo 100 conversas, sem paginação. Por que importa: a sidebar some com o histórico depois de 100 conversas. Mexe no contrato (`docs/api-contract.md`, do líder) e no backend.

## Pequenos ajustes

Achados não bloqueantes das revisões.

- **Frontend, `ChatPage.tsx`:** os estados `pending` e `local` guardam uma conversa só. Com dois envios ao mesmo tempo em conversas diferentes, o "Consultando…" de uma some antes da hora. Se a resposta da primeira conversa chegar por último, ela sobrescreve `local`, e a segunda mostra mensagens e total antigos até recarregar. Correção: guardar `pending` e `local` por id (um mapa por conversa).
- **Frontend, `ChatPage.tsx`:** depois de um 502, buscar a conversa de novo, para o total na tela bater com o servidor na hora. Hoje o gasto da pergunta que falhou só aparece na próxima resposta ou ao recarregar.
- **Frontend, testes:** falta o teste do caso "não navegar para a conversa recém-criada quando o usuário já saiu da tela de origem".
- **Frontend, conversa vazia:** a conversa recém-criada fica vazia se o envio falhar por rede ou timeout, porque só é apagada em 429/5xx.
- **Frontend, interval do 429:** a contagem continua rodando depois de zerar, até o próximo envio. Custo desprezível.
- **Backend, timeout:** o timeout de 60 s cobre também a gravação. Se o LLM responder perto de 60 s, a gravação estoura e devolve 500 depois de uma chamada paga.
- **Backend, `internal/agent/tools.go`:** se `PickTeamID` apontar para um time fora dos dois da partida, `pickedBy` sai `""` em vez de "decider". Dado inconsistente, e não há teste.
- **Backend, `internal/middleware/rate_limit.go` (perto da linha 108):** quando o retorno do script Redis tem tamanho inesperado, o log sai "rate limit: <nil>". O 503 está certo; só o texto do log está ruim.
- **Backend, avaliação (`make eval`):** o corretor compara texto, não entende a frase. Passa com negação ("não foi 3x1") e não converte número por extenso. Um LLM como juiz para as respostas de texto livre resolveria isso. Custo: mais uma chamada paga por caso.
- **Backend, medir o `deepseek-v4.1-flash`:** ele é o `LLM_MODEL` do `.env` local hoje, mas o baseline foi medido só com o `glm-5.3-flash`. Em `backend/`, rodar: `make eval MODEL=glm-5.3-flash,deepseek-v4.1-flash`. Gasta cota do OpenCode.
- **Backend, repetir o baseline:** o baseline veio de uma única execução, e a nota varia. Rodar umas 3 vezes antes de comparar mudanças.
- **Backend, última iteração do agente:** vai sem `tools`. Alguns provedores exigem as definições quando o histórico tem tool calls. Não deu problema com o OpenCode, mas manter as tools com `tool_choice: "none"` seria mais portável. Mexe em `internal/agent/agent.go`.
- **Frontend, links (`MarkdownLink.tsx`):** só `http:`, `https:` e `mailto:` devem ser clicáveis. Hoje `[HLTV](www.hltv.org)` abre uma página errada do próprio app. Mostrar o destino com `title={href}`, porque o texto do link pode esconder o endereço.
- **Frontend, erro de renderização (`Markdown.tsx`):** lista aninhada milhares de níveis deixa a página em branco. Um error boundary deveria mostrar o texto puro.
- **Frontend, acessibilidade:** tabela e código curtos viram parada de Tab sem precisar. Usar `tabIndex` só quando houver rolagem. Notas de rodapé repetem ids entre mensagens. Usar `clobberPrefix` por mensagem.
- **Frontend, texto do markdown:** `2*1 e 3*0` vira itálico. "2026. Foi" vira lista numerada. `<br>` sozinho na linha faz as quebras seguintes sumirem. Imagem sem texto alternativo some.
- **Frontend, desempenho:** as respostas são reprocessadas a cada segundo na contagem do 429. Usar `React.memo` na mensagem. O bundle JS foi de 89 kB para 139 kB gzip. Dá para carregar o markdown só ao abrir o chat (import dinâmico).
