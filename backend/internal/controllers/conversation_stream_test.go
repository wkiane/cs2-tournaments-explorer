package controllers_test

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/willa/claude_tempplate/backend/internal/agent"
	"github.com/willa/claude_tempplate/backend/internal/controllers"
	"github.com/willa/claude_tempplate/backend/internal/models"
	"github.com/willa/claude_tempplate/backend/internal/testutil"
)

// Os testes daqui usam servidor de verdade: app.Test só entrega a resposta inteira, no fim.

func serve(t *testing.T, r controllers.ChatRunner, db *gorm.DB) (addr string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	app := convApp(db, r)
	go func() { _ = app.Listener(ln, fiber.ListenConfig{DisableStartupMessage: true}) }()
	t.Cleanup(func() { _ = app.ShutdownWithTimeout(time.Second) })
	return ln.Addr().String()
}

func committedConv(t *testing.T, db *gorm.DB) string {
	t.Helper()
	id := newConv(t, db)
	t.Cleanup(func() { _ = models.DeleteConversation(db, id) })
	return id
}

func readUntil(t *testing.T, r *bufio.Reader, prefix string) string {
	t.Helper()
	for {
		line, err := r.ReadString('\n')
		require.NoError(t, err, "esperando %q", prefix)
		if strings.HasPrefix(line, prefix) {
			return line
		}
	}
}

// Ponta a ponta com um provedor falso: o delta chega enquanto o LLM ainda está respondendo.
func TestConversationController_SendMessage_ChegaAosPoucos(t *testing.T) {
	db := testutil.Pool(t)
	id := committedConv(t, db)
	release := make(chan struct{})
	llm := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, `data: {"id":"1","choices":[{"index":0,"delta":{"content":"A final "}}]}`+"\n\n")
		w.(http.Flusher).Flush()
		<-release
		fmt.Fprint(w, `data: {"id":"1","choices":[{"index":0,"delta":{"content":"foi 2x1"},"finish_reason":"stop"}]}`+"\n\ndata: [DONE]\n\n")
	}))
	defer llm.Close()
	released := false
	defer func() {
		if !released {
			close(release)
		}
	}()
	addr := serve(t, agent.New(agent.NewOpenAI(llm.URL, "k", "m"), db), db)

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Post("http://"+addr+"/conversations/"+id+"/messages", "application/json", strings.NewReader(`{"content":"oi"}`))
	require.NoError(t, err)
	defer resp.Body.Close()
	r := bufio.NewReader(resp.Body)

	readUntil(t, r, "event: delta")
	assert.Equal(t, `data: {"text":"A final "}`+"\n", readUntil(t, r, "data: "))
	released = true
	close(release)

	rest, err := io.ReadAll(r)
	require.NoError(t, err)
	assert.Contains(t, string(rest), "event: done\n")
	assert.Contains(t, string(rest), "A final foi 2x1")
}

func TestConversationController_SendMessage_ClienteDesconectaEMesmoAssimGrava(t *testing.T) {
	db := testutil.Pool(t)
	id := committedConv(t, db)
	gone := make(chan struct{})
	runner := runFunc(func(ctx context.Context, emit agent.Emit) (*agent.Result, error) {
		emit("delta", agent.Delta{Text: "a"})
		<-gone
		for range 50 { // várias escritas: o servidor só percebe a queda ao escrever
			emit("delta", agent.Delta{Text: "b"})
			time.Sleep(2 * time.Millisecond)
		}
		if err := ctx.Err(); err != nil {
			return &agent.Result{}, err
		}
		return &agent.Result{Reply: "resposta completa", Usage: models.Usage{InputTokens: 7, OutputTokens: 2}}, nil
	})
	addr := serve(t, runner, db)

	conn, err := net.Dial("tcp", addr)
	require.NoError(t, err)
	require.NoError(t, conn.SetDeadline(time.Now().Add(5*time.Second)))
	const body = `{"content":"oi"}`
	fmt.Fprintf(conn, "POST /conversations/%s/messages HTTP/1.1\r\nHost: x\r\nContent-Type: application/json\r\nContent-Length: %d\r\n\r\n%s", id, len(body), body)
	readUntil(t, bufio.NewReader(conn), "event: delta")
	require.NoError(t, conn.Close())
	close(gone)

	require.Eventually(t, func() bool { return countMsgs(db, id) == 2 }, 5*time.Second, 20*time.Millisecond)
	msgs, err := models.ConversationMessages(db, id, 0)
	require.NoError(t, err)
	assert.Equal(t, "resposta completa", msgs[1].Content)
	got, err := models.FindConversation(db, id)
	require.NoError(t, err)
	assert.Equal(t, models.Usage{InputTokens: 7, OutputTokens: 2}, got.Usage)
}
