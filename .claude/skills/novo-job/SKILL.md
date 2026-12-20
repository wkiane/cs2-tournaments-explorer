---
name: novo-job
description: Cria um job de fila com asynq (Redis) no backend deste projeto, com producer, handler testável e fila prefixada pelo nome do projeto. Use ao criar qualquer processamento assíncrono (email, webhook, relatório, etc).
---

# Novo job (asynq)

Siga o ciclo da skill `go-tdd`: teste do handler primeiro.

## Estrutura

Um arquivo por job em `internal/jobs/`:

```go
package jobs

const TypeSendWelcomeEmail = "email:welcome"

type SendWelcomeEmailPayload struct {
	UserID uint `json:"user_id"`
}

// Producer: chamado pelo controller ou model.
func NewSendWelcomeEmailTask(userID uint) (*asynq.Task, error) {
	b, err := json.Marshal(SendWelcomeEmailPayload{UserID: userID})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeSendWelcomeEmail, b, asynq.MaxRetry(5)), nil
}

// Handler: dependências injetadas, testável sem Redis.
type SendWelcomeEmailHandler struct {
	DB     *gorm.DB
	Mailer Mailer
}

func (h *SendWelcomeEmailHandler) ProcessTask(ctx context.Context, t *asynq.Task) error {
	var p SendWelcomeEmailPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("payload inválido: %w", asynq.SkipRetry)
	}
	// ...
	return nil
}
```

## Fila com prefixo do projeto

O asynq não prefixa chaves. O isolamento entre projetos vem do **nome da fila**, sempre `REDIS_PREFIX:<fila>`:

```go
// internal/jobs/queues.go
func Queue(name string) string { return os.Getenv("REDIS_PREFIX") + ":" + name }

// ao enfileirar
client.Enqueue(task, asynq.Queue(jobs.Queue("default")))

// no worker
asynq.Config{Queues: map[string]int{
	jobs.Queue("critical"): 6,
	jobs.Queue("default"):  3,
}}
```

Nunca enfileire sem `asynq.Queue(...)`: cairia na fila `default` compartilhada com outros projetos no mesmo Redis.

## Teste

Teste o `ProcessTask` direto, sem Redis:

```go
func TestSendWelcomeEmail(t *testing.T) {
	db := testutil.DB(t)
	mailer := &fakeMailer{}
	h := &jobs.SendWelcomeEmailHandler{DB: db, Mailer: mailer}
	task, _ := jobs.NewSendWelcomeEmailTask(1)

	err := h.ProcessTask(context.Background(), task)

	require.NoError(t, err)
	assert.Len(t, mailer.sent, 1)
}
```

Cubra: sucesso, payload inválido (retorna `SkipRetry`) e erro transitório (retorna erro para retry).

## Redis local

Container `ad6df7a21933`, `REDIS_ADDR` no `backend/.env`. Nunca rode `FLUSHALL` nem `FLUSHDB`: o Redis é compartilhado com outros projetos.
