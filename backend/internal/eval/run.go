package eval

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"text/tabwriter"
	"time"

	"github.com/google/uuid"

	"github.com/willa/claude_tempplate/backend/internal/agent"
)

// Runner é o agente sob medição; o mesmo que a API usa.
type Runner interface {
	Run(ctx context.Context, sessionID string, history []agent.Message, emit agent.Emit) (*agent.Result, error)
}

// CategoryScore é o placar de uma categoria.
type CategoryScore struct{ Passed, Total int }

type Summary struct {
	Model                     string
	Total, Passed, Errors     int
	ToolHits, ToolTotal       int
	AvgTime                   time.Duration
	InputTokens, OutputTokens int64
	Categories                map[string]CategoryScore
}

// Run faz um caso por vez (para não bater no limite do provedor) e imprime uma linha por caso.
func Run(ctx context.Context, r Runner, cases []Case, timeout time.Duration, out io.Writer) Summary {
	s := Summary{Total: len(cases), Categories: map[string]CategoryScore{}}
	var elapsed time.Duration
	for _, c := range cases {
		start := time.Now()
		res, err := ask(ctx, r, c, timeout)
		took := time.Since(start)
		elapsed += took
		if res != nil { // o erro também gasta tokens
			s.InputTokens += res.Usage.InputTokens
			s.OutputTokens += res.Usage.OutputTokens
		}
		cat := s.Categories[c.Category]
		cat.Total++
		line := func(status string) { fmt.Fprintf(out, "%-5s %-26s %s\n", status, c.ID, seconds(took)) }

		// ERRO não é resposta errada: o modelo nem chegou a responder (rede, cota, timeout).
		switch {
		// o modelo respondeu, mas mal (vazio ou preso chamando ferramentas): conta contra ele
		case errors.Is(err, agent.ErrTooManyIterations), errors.Is(err, agent.ErrEmptyReply):
			line("FALHA")
			fmt.Fprintf(out, "      %v\n", err)
		case err != nil:
			s.Errors++
			line("ERRO")
			fmt.Fprintf(out, "      %v\n", err)
		default:
			if len(c.Tools) > 0 {
				s.ToolTotal++
				if ToolsOK(c, res.ToolCalls) {
					s.ToolHits++
				}
			}
			if ok, reasons := Score(c, res.Reply); ok {
				s.Passed++
				cat.Passed++
				line("OK")
			} else {
				line("FALHA")
				for _, reason := range reasons {
					fmt.Fprintf(out, "      %s\n", reason)
				}
				fmt.Fprintf(out, "      resposta: %q\n", res.Reply)
			}
		}
		s.Categories[c.Category] = cat
	}
	if s.Total > 0 {
		s.AvgTime = elapsed / time.Duration(s.Total)
	}
	return s
}

func ask(ctx context.Context, r Runner, c Case, timeout time.Duration) (*agent.Result, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	history := append(slices.Clone(c.History), agent.Message{Role: "user", Content: c.Question})
	return r.Run(ctx, uuid.NewString(), history, nil)
}

func seconds(d time.Duration) string { return fmt.Sprintf("%.1fs", d.Seconds()) }

// PrintSummary mostra os modelos lado a lado: acerto, custo (tokens) e velocidade.
func PrintSummary(out io.Writer, sums []Summary) {
	w := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "\nMODELO\tACERTOS\tFERRAMENTA\tERROS\tTEMPO MÉDIO\tTOKENS (entrada/saída)")
	for _, s := range sums {
		fmt.Fprintf(w, "%s\t%d/%d\t%d/%d\t%d\t%s\t%d/%d\n",
			s.Model, s.Passed, s.Total, s.ToolHits, s.ToolTotal, s.Errors, seconds(s.AvgTime), s.InputTokens, s.OutputTokens)
	}
	fmt.Fprintln(w, "\nMODELO\tCATEGORIA\tACERTOS")
	for _, s := range sums {
		for _, name := range slices.Sorted(maps.Keys(s.Categories)) {
			fmt.Fprintf(w, "%s\t%s\t%d/%d\n", s.Model, name, s.Categories[name].Passed, s.Categories[name].Total)
		}
	}
	_ = w.Flush()
}
