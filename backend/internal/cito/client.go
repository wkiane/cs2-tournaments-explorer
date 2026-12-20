// Package cito é o cliente HTTP da Cito API, com limite de chamadas para o plano Free.
package cito

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"
)

const DefaultBaseURL = "https://api.citoapi.com/api/v1"

// maxRetryAfter: acima disso a cota está esgotada (ex. Retry-After até o próximo mês); falha em vez de esperar.
const maxRetryAfter = 60 * time.Second

var ErrCallLimit = errors.New("cito: limite de chamadas da execução atingido")

type Client struct {
	BaseURL  string
	APIKey   string
	HTTP     *http.Client
	Interval time.Duration // mínimo entre duas chamadas
	MaxCalls int           // aborta ao passar disso
	Retry429 time.Duration // espera padrão se a resposta 429 não trouxer Retry-After

	Calls int // chamadas HTTP feitas (inclui o retry de 429)
	last  time.Time
}

// Get faz GET em path (com query) e devolve o corpo. Em 429 espera e tenta uma vez.
func (c *Client) Get(ctx context.Context, path string) ([]byte, error) {
	body, status, wait, err := c.do(ctx, path)
	if err == nil && status == http.StatusTooManyRequests {
		if wait > maxRetryAfter {
			return nil, fmt.Errorf("cito: cota da Cito esgotada (Retry-After %s)", wait)
		}
		if err = sleep(ctx, wait); err == nil {
			body, status, _, err = c.do(ctx, path)
		}
	}
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("cito: GET %s respondeu %d", path, status)
	}
	return body, nil
}

func (c *Client) do(ctx context.Context, path string) (body []byte, status int, retryAfter time.Duration, err error) {
	if c.Calls >= c.MaxCalls {
		return nil, 0, 0, ErrCallLimit
	}
	if err = sleep(ctx, time.Until(c.last.Add(c.Interval))); err != nil {
		return
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+path, nil)
	if err != nil {
		return
	}
	req.Header.Set("x-api-key", c.APIKey)
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	c.Calls++
	c.last = time.Now()
	resp, err := hc.Do(req)
	if err != nil {
		// url.Error repete a URL, nunca a chave (ela só vai no header).
		return nil, 0, 0, fmt.Errorf("cito: GET %s falhou: %w", path, err)
	}
	defer resp.Body.Close()
	retryAfter = c.Retry429
	if s, convErr := strconv.Atoi(resp.Header.Get("Retry-After")); convErr == nil {
		retryAfter = time.Duration(s) * time.Second
	}
	body, err = io.ReadAll(resp.Body)
	return body, resp.StatusCode, retryAfter, err
}

func sleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	select {
	case <-time.After(d):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
