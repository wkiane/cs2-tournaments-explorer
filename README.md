# cs2-tournaments-explorer

[![CI](https://github.com/wkiane/cs2-tournaments-explorer/actions/workflows/ci.yml/badge.svg)](https://github.com/wkiane/cs2-tournaments-explorer/actions/workflows/ci.yml)

Site para explorar torneios de CS2 (classificação, partidas e equipes), com um chat de IA que responde em português sobre esses dados.

![Chat respondendo a uma pergunta sobre quem a FURIA venceu nos playoffs do major: a pergunta aparece digitada, o agente consulta o banco de dados e a resposta, com uma tabela, chega aos poucos.](docs/imagens/chat.gif)

*Dados do PGL Major Singapore 2026, com resposta real do modelo `deepseek-v4.1-flash`.*

## Como rodar

Instale antes: [Docker](https://docs.docker.com/get-started/get-docker/) com Compose, [Go](https://go.dev/doc/install) 1.27+, [Node.js](https://nodejs.org/en/download) 20.19+ (linha 20) ou 22.12+, `make` e Git. Deixe o Docker aberto.

**1. Baixe o projeto.** Os próximos comandos rodam todos nesta pasta.

```bash
git clone https://github.com/wkiane/cs2-tournaments-explorer.git
cd cs2-tournaments-explorer
```

**2. Prepare tudo.** Este comando cria o `backend/.env`, liga os bancos no Docker, instala o frontend e cria as tabelas. Você não precisa configurar banco nem senha.

```bash
make setup
```

**3. Coloque as chaves.** Abra o arquivo `backend/.env` no seu editor, ou com o comando abaixo. As duas chaves são opcionais.

```bash
nano backend/.env
```

| Chave | Para que serve | Sem ela |
|---|---|---|
| `CITO_API_KEY` | Dados dos torneios. Grátis em https://citoapi.com/signup | As telas ficam vazias |
| `OPENCODE_API_KEY` | Chat com IA. Crie em https://opencode.ai (o uso pode ser cobrado) | Só o chat não responde |

**4. Carregue os dados.** Pule este passo se você não colocou a `CITO_API_KEY`.

```bash
make -C backend import-event EVENT=pgl-major-singapore-2026,pgl-major-singapore-2026-stage-1,pgl-major-singapore-2026-stage-2
```

**5. Inicie o projeto.** Depois abra http://localhost:5173 no navegador.

```bash
make dev
```

Para parar, aperte `Ctrl+C` no terminal.

Nos próximos dias, rode só `make dev`.

### Se algo der errado

| O que aparece | O que fazer |
|---|---|
| `Cannot connect to the Docker daemon` | Abra o Docker e rode o mesmo comando de novo. |
| `Porta 3000 já está em uso` (ou 5173) | [Ache o programa que usa a porta](docs/configuracao.md#portas), feche-o e rode `make dev` de novo. |
| O Docker diz que a porta 5433 ou 6380 está em uso | [Ache o programa que usa a porta](docs/configuracao.md#portas), feche-o e rode o mesmo comando de novo. |
| `CITO_API_KEY obrigatória` | Preencha a chave em `backend/.env` (passo 3) e repita o passo 4. |
| `Chat indisponível: chave do LLM não configurada` | Preencha `OPENCODE_API_KEY` em `backend/.env`. Pare com `Ctrl+C` e rode `make dev`. |
| Telas com erro, ou banco "Fora do ar" em http://localhost:5173/status | Rode `make services`. Se continuar, [confira a API e o banco](docs/configuracao.md#conferir-se-a-api-está-no-ar). |
| Erro depois de atualizar o projeto | Rode `npm --prefix frontend install` e `make -C backend migrate-up`. |
| `make dev` falha no macOS | Use [dois terminais](docs/configuracao.md#rodar-em-dois-terminais). |

Veja também: [desligar os bancos ou apagar os dados](docs/configuracao.md#desligar-os-bancos) e [limites da importação](docs/configuracao.md#importação-de-dados-cito-api).

## Telas

Prints do app com os dados do PGL Major Singapore 2026.

**Classificação**

![Tabela de classificação do PGL Major Singapore 2026, com a FURIA em 1º lugar, a Natus Vincere em 2º e os prêmios de cada colocação.](docs/imagens/classificacao.png)

**Partidas**

![Lista de partidas do PGL Major Singapore 2026, com a grand final Natus Vincere 1x3 FURIA, o placar de cada mapa e quem venceu cada um.](docs/imagens/partidas.png)

**Equipe**

![Página da FURIA no PGL Major Singapore 2026, com 6 vitórias e nenhuma derrota, a colocação em 1º lugar e as partidas.](docs/imagens/equipe.png)

## O que tem de interessante

- **Agente com tool calling.** O modelo consulta 4 ferramentas só de leitura no Postgres, em até 5 rodadas.
- **Respostas em streaming (SSE).** Você vê as ferramentas sendo consultadas e o texto chegando aos poucos.
- **Eval com 22 perguntas.** 18/22 com `glm-5.3-flash`, em uma execução. [Detalhes](docs/eval.md).
- **Tokens por conversa.** Cada conversa mostra quanto gastou no modelo.
- **Rate limit atômico no Redis.** Um script Lua conta as três janelas de uma vez. Se o Redis cair, o chat bloqueia (fail-closed).
- **Testes no backend e no frontend.** O backend segue TDD. Frontend com Vitest.

Stack: Go 1.27 com Fiber v3 e GORM, Postgres, Redis, React, TypeScript, Tailwind e Vite.

## Testes

Na raiz, backend e frontend juntos. Precisa do Docker instalado e ligado. Na primeira vez, precisa de internet, porque o Go baixa o migrate e as dependências.

O GitHub Actions roda testes, lint, typecheck e build a cada push na `main` e em cada pull request (`.github/workflows/ci.yml`).

```bash
make test
```

`make test` não chama o LLM e não gasta cota. Para rodar cada parte:

```bash
make -C backend test       # migrations no banco de teste e go test -p 1 ./...
make -C backend vet
npm --prefix frontend test
npm --prefix frontend run lint
npm --prefix frontend run typecheck
npm --prefix frontend run build
```

## Estrutura

- `backend/`: API em Go (`cmd/`, `internal/`, `migrations/`).
- `frontend/`: interface em React, com Vite.
- `docs/`: guias e contrato da API.
- `docker-compose.yml`: Postgres e Redis para desenvolvimento.

## Documentação

- [Configuração](docs/configuracao.md): rodar em dois terminais, desligar os bancos, variáveis, importação, rotas de consulta e telas.
- [Chat com IA](docs/chat.md): streaming, tokens, rate limit e problemas comuns.
- [Eval do chat](docs/eval.md): como medir o chat e o resultado atual.
- [Contrato da API](docs/api-contract.md): formato das respostas, erros e endpoints.
- [Melhorias e pendências](docs/melhorias.md): o que falta, inclusive antes de um deploy.

## Aviso de uso local

A API não tem login. Por isso ela só escuta em `127.0.0.1` (`APP_HOST`), e quem acessa a API vê todas as conversas. Não coloque o app na internet antes das pendências da seção "Antes do deploy" em [docs/melhorias.md](docs/melhorias.md).

## Desenvolvimento com agentes

Os agentes e as skills que ajudaram a construir o projeto ficam em `.claude/`: papéis, regras e roteiros de tarefa.

## Licença

MIT. Veja [LICENSE](LICENSE). Os dados de CS2 vêm da Cito API e não estão no repositório, só aparecem nas imagens. Nomes e logos pertencem às equipes e aos organizadores.
