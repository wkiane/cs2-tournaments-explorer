# Projeto web

## Estrutura

- `frontend/`: interface. Dono: agente `frontend`.
- `backend/`: API e dados. Dono: agente `backend`.
- `docs/api-contract.md`: contrato entre os dois. Dono: agente `lider`.
- `README.md` e resto de `docs/`: Dono: agente `docs`.

## Agentes (`.claude/agents/`)

- `lider`: roda como agente principal (via `.claude/settings.json`). Planeja, delega e faz merge.
- `frontend`, `backend` e `docs`: subagentes. Cada tarefa roda num git worktree próprio e termina com um commit no branch do worktree.
- `revisor`: subagente só de leitura. Revisa cada branch antes do merge.

Fluxo: contrato → implementar → revisar → merge → documentar → revisar → merge.

## Stack

- Backend: Go + Fiber, MVC, TDD (teste antes da feature). Testes obrigatórios em models e controllers.
- Frontend: React + TypeScript + Tailwind. Um componente por arquivo, chamadas de API só em `services/`, context + reducer só quando props não bastam.
- Postgres: container `6bb186599caa` (5432). Banco = nome da pasta raiz (`claude_tempplate`), testes em `claude_tempplate_test`.
- Redis (filas): container `ad6df7a21933` (6379). Chaves e filas com prefixo = nome da pasta raiz.
- Credenciais em `backend/.env` (fora do git). `.worktreeinclude` copia o `.env` para cada worktree.

## Skills do projeto (`.claude/skills/`)

- `nova-feature` (lider), `go-tdd`, `nova-migration`, `novo-job` (backend), `novo-recurso-front`, `frontend-design` (frontend), `webapp-testing` (frontend, revisor)
- `ponytail` (frontend e backend: menor mudança completa) e `ponytail-review` (critérios do revisor). Origem: github.com/DietrichGebert/ponytail (MIT)
- Playwright: `~/.venvs/playwright/bin/python`

## Regras gerais

- Cada agente só edita a própria pasta.
- Mudanças de API passam primeiro pelo contrato.
- Commits no formato `<area>: <resumo>` (ex: `backend: rota de login`).
