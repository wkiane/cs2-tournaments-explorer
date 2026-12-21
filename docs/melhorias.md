# Backlog do chat com IA

Pendências levantadas nas revisões das features de chat, conversas salvas e rate limit.

## Próximas features

1. **Streaming das respostas (SSE).** Hoje a resposta aparece inteira no fim, depois de 3 a 20 s. Mostrar o texto e as ferramentas chamadas à medida que chegam.
   Estimativa: 1 a 2 h (contrato, backend, frontend). Mexe em `POST /conversations/:id/messages`.

2. **Login ou separação de conversas por usuário.** Hoje todas as conversas aparecem para quem abre o app (uso local).
   Por que importa: é obrigatório antes de publicar. Opções: login de verdade, ou um id anônimo por navegador (cookie) como passo menor.

3. **Usar a chave do próprio usuário (BYOK).** Se o item 2 entrar, rever o rate limit: quem usa a própria chave provavelmente não deve contar no teto global de 1000/dia.

4. **Renderizar markdown nas respostas.** Os modelos respondem com negrito, listas e tabelas, e hoje o front mostra texto puro.

## Antes do deploy

1. **Proxy/TrustProxy.** Seguir a nota do README (TrustProxy, `TrustProxyConfig.Proxies`, `ProxyHeader` sobrescrito pelo proxy e `EnableIPValidation`). Sem isso, todos os visitantes dividem um limite por IP só. O comentário em `backend/internal/middleware/rate_limit.go` (linhas 66 a 70) cita só `TrustProxy` e precisa ser atualizado.

2. **Paginação da sidebar.** Hoje `GET /conversations` devolve no máximo 100 conversas, sem paginação. Por que importa: a sidebar some com o histórico depois de 100 conversas. Mexe no contrato (`docs/api-contract.md`, do líder) e no backend.

3. **Script de avaliação dos modelos versionado.** A comparação `glm-5.3-flash` / `hy4-flash` / `mimo-v2.6-flash` foi manual (6 perguntas). Versionar um script para repetir a conta ao trocar de modelo ou de prompt.

## Pequenos ajustes

Achados não bloqueantes das revisões.

- **Frontend, `ChatPage.tsx`:** o estado `pending` é único (linha 45). Se o usuário enviar em duas conversas ao mesmo tempo, o "Consultando…" de uma some antes da hora. As respostas vão para a conversa certa.
- **Frontend, testes:** falta o teste do caso "não navegar para a conversa recém-criada quando o usuário já saiu da tela de origem".
- **Frontend, conversa vazia:** a conversa recém-criada fica vazia se o envio falhar por rede ou timeout, porque só é apagada em 429/5xx.
- **Frontend, interval do 429:** a contagem continua rodando depois de zerar, até o próximo envio. Custo desprezível.
- **Backend, timeout:** o timeout de 60 s cobre também a gravação. Se o LLM responder perto de 60 s, a gravação estoura e devolve 500 depois de uma chamada paga.
- **Backend, `internal/agent/tools.go`:** se `PickTeamID` apontar para um time fora dos dois da partida, `pickedBy` sai `""` em vez de "decider". Dado inconsistente, e não há teste.
- **Backend, `internal/middleware/rate_limit.go` (perto da linha 108):** quando o retorno do script Redis tem tamanho inesperado, o log sai "rate limit: <nil>". O 503 está certo; só o texto do log está ruim.
- **Backend, última iteração do agente:** vai sem `tools`. Alguns provedores exigem as definições quando o histórico tem tool calls. Não deu problema com o OpenCode, mas manter as tools com `tool_choice: "none"` seria mais portável. Mexe em `internal/agent/agent.go`.
