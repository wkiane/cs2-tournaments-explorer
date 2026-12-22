# Eval do chat

Eval é uma prova para o chat. Tem 22 perguntas com resposta certa já conhecida (o gabarito). O comando faz cada pergunta ao agente real e compara a resposta com o gabarito escrito em `cases.json`. O gabarito foi montado a partir do banco. Se os dados importados mudarem, confira o gabarito de novo.

Os casos ficam em `backend/internal/eval/cases.json`. O código está em `backend/internal/eval/` e `backend/cmd/eval/`.

## Como rodar

Dentro de `backend/`:

```bash
make eval                      # todos os casos, com o modelo LLM_MODEL
make eval MODEL=a,b            # compara modelos (um por vez, separados por vírgula)
make eval CASE=final-placar    # roda só um caso
```

- Isso gasta cota do OpenCode. Cada pergunta chama o LLM, e cada modelo repete as 22.
- `make test` não chama o LLM. Ele usa um modelo falso. Não gasta cota.

Pré-requisitos:

1. Postgres no ar (o `make eval` usa o banco de dev, `DATABASE_URL`).
2. `OPENCODE_API_KEY` preenchida em `backend/.env`.
3. `REDIS_ADDR` preenchida em `backend/.env`. O eval não usa o Redis, mas a configuração exige a variável. O `.env.example` já traz o valor.
4. Evento `pgl-major-singapore-2026` importado (veja [importação de dados](configuracao.md#importação-de-dados-cito-api)).

Se o evento faltar, o comando para antes de gastar cota.

## Como ler o resultado

Cada caso sai numa linha. Exemplo (formato real, tempos inventados):

```
OK    final-placar    4.2s
FALHA navi-campanha   6.1s
      faltou um de: ["5x3" "5 vitorias" ...]
      resposta: "..."
```

- **OK**: a resposta passou no gabarito.
- **FALHA**: o modelo respondeu, mas errou. Ou não deu resposta final (vazia, ou passou do limite de 5 rodadas de ferramentas).
- **ERRO**: a chamada falhou (rede, cota, timeout de 60 s). O modelo nem respondeu.

**FERRAMENTA** não é um status por linha. É uma coluna da tabela final (`FERRAMENTA`, por modelo). Ela conta só os casos com `tools` em que o modelo deu resposta final, e mostra quantos usaram uma das ferramentas esperadas. Por isso o baseline tem 17 e não 18: `mapa-mais-jogado` terminou com resposta vazia, então não entrou na conta.

No fim sai uma tabela com acertos, ferramenta, erros, tempo médio e tokens. Depois, uma tabela por categoria.

Código de saída:

- Falha de configuração ou infra (caso inválido, banco fora, evento faltando, variável vazia, todos os casos com ERRO) sai com código diferente de zero.
- Resposta errada (FALHA) não. É resultado da medição, e o comando sai com código zero.

## Como adicionar um caso

1. Confira a resposta certa no banco antes de escrever o caso. Na raiz, com os containers no ar:

   ```bash
   docker compose exec postgres psql -U postgres -d hltv_rag -c "select m.stage_name, t1.name, m.team1_score, t2.name, m.team2_score from matches m join events e on e.id=m.event_id join teams t1 on t1.id=m.team1_id join teams t2 on t2.id=m.team2_id where e.slug='pgl-major-singapore-2026' and m.stage_name ilike '%final%';"
   ```

2. Acrescente um objeto no JSON:

   ```json
   {
     "id": "final-placar-exemplo",
     "category": "partidas",
     "question": "Qual foi o placar da grande final no PGL Major Singapore 2026 (evento principal, sem contar os Stages 1 e 2)?",
     "facts": [["furia"], ["natus vincere", "navi"], ["3x1", "1x3"]],
     "forbidden": ["re:\\b(natus vincere|navi) (venceu|derrotou|bateu)( a| o)? (furia)\\b"],
     "tools": ["search_matches"]
   }
   ```

Campos:

| Campo | Obrigatório | Para quê |
|---|---|---|
| `id` | sim | nome único do caso |
| `category` | sim | agrupa no resumo (ex.: `partidas`) |
| `question` | sim | a pergunta |
| `facts` | sim | lista de grupos. A resposta precisa ter **um** item de **cada** grupo |
| `forbidden` | não | se algum item aparecer, o caso falha |
| `tools` | não | ferramentas esperadas. Vazio = não mede ferramenta. Valores válidos: `list_events`, `get_standings`, `search_matches`, `get_team` |
| `history` | não | conversa anterior (`[{"role": "user", "content": "..."}, ...]`), para perguntas de acompanhamento |

Regras dos itens de `facts` e `forbidden`:

- Texto normal: "furia" acha "FURIA". Não diferencia maiúscula nem acento.
- `*` no fim: radical. `"nao encontr*"` acha "não encontrei" e "não encontrado".
- `re:` no começo: regex sobre o texto já normalizado (minúsculo, sem acento). Ex.: `"re:\\b(navi) (venceu)\\b"`.
- Placar: "3-1", "3 a 1" e "3 x 1" viram "3x1". Escreva o placar como `3x1`.

Se o JSON tiver erro (campo digitado errado, regex inválida, ferramenta que não existe), o comando nem roda. Ele avisa antes de gastar cota.

## Limites do corretor

- Ele compara texto. Não entende a frase.
- Passa mesmo com negação: "não foi 3x1" passa em `3x1`.
- Não converte número por extenso. Se a resposta diz "cinco" e o gabarito só tem "5", falha. Alguns casos listam as duas formas ("5" e "cinco") para não reprovar resposta certa.
- O resultado varia entre execuções. Uma rodada não prova nada sozinha.

## Baseline (2026-12-21)

Uma execução, modelo `glm-5.3-flash`.

- Acertos: **18/22**.
- Ferramenta: **17/17**.
- Erros (ERRO): **0**.
- Tempo médio: **5,4 s**.
- Tokens: **72350** de entrada, **3527** de saída.

Por categoria:

| Categoria | Acertos |
|---|---|
| partidas | 5/5 |
| classificacao | 3/3 |
| acompanhamento | 3/3 |
| sem-resposta | 4/4 |
| campanha | 1/2 |
| estatistica | 2/5 |

Falhas: `navi-campanha`, `furia-mapas-vencidos`, `navi-mirage`, `mapa-mais-jogado`. As quatro são perguntas de contagem. Por isso a próxima ferramenta é de estatística (ver [melhorias](melhorias.md)).
