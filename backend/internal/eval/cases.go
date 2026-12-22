package eval

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/willa/claude_tempplate/backend/internal/agent"
)

// Case é uma pergunta com gabarito: a resposta certa é conhecida antes de perguntar.
type Case struct {
	ID        string          `json:"id"`
	Category  string          `json:"category"` // mostra ONDE o chat erra, não só quanto
	Question  string          `json:"question"`
	History   []agent.Message `json:"history"`   // fixo: a pergunta de acompanhamento parte sempre do mesmo ponto
	Facts     [][]string      `json:"facts"`     // todos os grupos; em cada um basta uma alternativa
	Forbidden []string        `json:"forbidden"` // o que denuncia resposta inventada
	Tools     []string        `json:"tools"`     // vazio = não medimos a ferramenta
}

// O gabarito é versionado junto com o código: assim duas medições são comparáveis.
//
//go:embed cases.json
var casesJSON []byte

// Load devolve os casos embutidos, já validados.
func Load() ([]Case, error) { return Parse(casesJSON) }

// Parse valida tudo antes de gastar cota: um caso torto daria uma nota errada.
func Parse(data []byte) ([]Case, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields() // erro de digitação num campo não pode passar calado
	var cases []Case
	if err := dec.Decode(&cases); err != nil {
		return nil, fmt.Errorf("eval: casos: %w", err)
	}
	if len(cases) == 0 {
		return nil, errors.New("eval: nenhum caso")
	}
	seen := map[string]bool{}
	for _, c := range cases {
		if err := c.validate(); err != nil {
			return nil, fmt.Errorf("eval: caso %q: %w", c.ID, err)
		}
		if seen[c.ID] {
			return nil, fmt.Errorf("eval: caso %q: id repetido", c.ID)
		}
		seen[c.ID] = true
	}
	return cases, nil
}

func (c Case) validate() error {
	blank := func(s string) bool { return strings.TrimSpace(s) == "" }
	if blank(c.ID) || blank(c.Category) || blank(c.Question) {
		return errors.New("id, category e question são obrigatórios")
	}
	if len(c.Facts) == 0 {
		return errors.New("facts obrigatório")
	}
	for _, g := range c.Facts {
		if len(g) == 0 || slices.ContainsFunc(g, blank) {
			return errors.New("grupo de facts vazio")
		}
	}
	for _, f := range c.Forbidden {
		if blank(f) {
			return errors.New("forbidden vazio")
		}
	}
	for _, item := range slices.Concat(append(c.Facts, c.Forbidden)...) {
		if expr, ok := strings.CutPrefix(item, rePrefix); ok {
			if _, err := regexp.Compile(expr); err != nil {
				return fmt.Errorf("regex inválida: %w", err)
			}
		}
	}
	for _, t := range c.Tools {
		if !slices.Contains(agent.ToolNames(), t) {
			return fmt.Errorf("ferramenta inexistente: %s", t)
		}
	}
	for _, m := range c.History {
		if (m.Role != "user" && m.Role != "assistant") || blank(m.Content) {
			return errors.New("history: role deve ser user ou assistant, com content")
		}
	}
	return nil
}
