package cito_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/willa/claude_tempplate/backend/internal/cito"
)

func newClient(url string) *cito.Client {
	return &cito.Client{BaseURL: url, APIKey: "segredo", MaxCalls: 20, Retry429: time.Millisecond}
}

func TestGet_EnviaHeaderEDevolveCorpo(t *testing.T) {
	var key, path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		key, path = r.Header.Get("x-api-key"), r.URL.RequestURI()
		w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()
	c := newClient(srv.URL)

	body, err := c.Get(context.Background(), "/cs2/events/x/matches?limit=200")

	require.NoError(t, err)
	assert.Equal(t, `{"ok":true}`, string(body))
	assert.Equal(t, "segredo", key)
	assert.Equal(t, "/cs2/events/x/matches?limit=200", path)
	assert.Equal(t, 1, c.Calls)
}

func TestGet_429EsperaETentaUmaVez(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits == 1 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	c := newClient(srv.URL)

	_, err := c.Get(context.Background(), "/p")

	require.NoError(t, err)
	assert.Equal(t, 2, hits)
	assert.Equal(t, 2, c.Calls)
}

func TestGet_429DuasVezesFalha(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	_, err := newClient(srv.URL).Get(context.Background(), "/p")

	assert.Error(t, err)
	assert.Equal(t, 2, hits)
}

func TestGet_LimiteDeChamadas(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	c := newClient(srv.URL)
	c.MaxCalls = 2

	_, err1 := c.Get(context.Background(), "/a")
	_, err2 := c.Get(context.Background(), "/b")
	_, err3 := c.Get(context.Background(), "/c")

	require.NoError(t, err1)
	require.NoError(t, err2)
	assert.ErrorIs(t, err3, cito.ErrCallLimit)
	assert.Equal(t, 2, hits)
}

func TestGet_IntervaloEntreChamadas(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(`{}`)) }))
	defer srv.Close()
	c := newClient(srv.URL)
	c.Interval = 50 * time.Millisecond

	start := time.Now()
	_, _ = c.Get(context.Background(), "/a")
	_, _ = c.Get(context.Background(), "/b")

	assert.GreaterOrEqual(t, time.Since(start), 50*time.Millisecond)
}

func TestGet_ErroNaoVazaChave(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	_, err := newClient(srv.URL).Get(context.Background(), "/p")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "401")
	assert.NotContains(t, err.Error(), "segredo")
}

func TestGet_RetryAfterLongoFalhaSemEsperar(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Header().Set("Retry-After", "120")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	start := time.Now()
	_, err := newClient(srv.URL).Get(context.Background(), "/p")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "cota da Cito esgotada")
	assert.Equal(t, 1, hits)
	assert.Less(t, time.Since(start), time.Second)
}
