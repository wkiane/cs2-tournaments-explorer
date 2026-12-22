// Package eval mede a qualidade das respostas do chat com perguntas de gabarito conhecido.
package eval

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/willa/claude_tempplate/backend/internal/agent"
)

// Score é o avaliador: código puro e determinístico, a mesma resposta dá sempre a mesma nota.
// Passa quando TODOS os grupos de fatos aparecem (basta uma alternativa por grupo) e nada proibido aparece.
// shortcut: compara texto, não entende a frase ("não foi 3x1" passa); use um LLM como juiz se isso pesar.
func Score(c Case, reply string) (bool, []string) {
	text := normalize(reply)
	found := func(s string) bool { return contains(text, normalize(s)) }
	var reasons []string
	for _, group := range c.Facts {
		if !slices.ContainsFunc(group, found) {
			reasons = append(reasons, fmt.Sprintf("faltou um de: %q", group))
		}
	}
	for _, f := range c.Forbidden {
		if found(f) {
			reasons = append(reasons, fmt.Sprintf("texto proibido: %q", f))
		}
	}
	return len(reasons) == 0, reasons
}

// ToolsOK mede o caminho (qual ferramenta o modelo usou), separado do resultado.
func ToolsOK(c Case, calls []agent.ToolCall) bool {
	return slices.ContainsFunc(calls, func(tc agent.ToolCall) bool { return slices.Contains(c.Tools, tc.Name) })
}

// Normalizar evita reprovar resposta certa só por causa do jeito de escrever.
var plain = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e", "í", "i",
	"ó", "o", "ô", "o", "õ", "o", "ú", "u", "ü", "u", "ç", "c",
	"*", "", "_", "", "`", "", "–", "-", "—", "-", "×", "x",
)

// "3 x 1", "3-1" e "3 a 1" viram "3x1". O \b impede que o 2 de "dust2 - 13" conte como placar.
var scoreRe = regexp.MustCompile(`\b(\d+)\s*(?:x|-|a)\s*(\d+)\b`)

func normalize(s string) string {
	return scoreRe.ReplaceAllString(plain.Replace(strings.ToLower(s)), "${1}x${2}")
}

// contains procura sub em text sem aceitar pedaços: "2" não está em "12", "3x1" não está em "13x1".
func contains(text, sub string) bool {
	if sub == "" {
		return false
	}
	for from := 0; ; {
		i := strings.Index(text[from:], sub)
		if i < 0 {
			return false
		}
		i += from
		if boundaryBefore(text[:i], sub) && boundaryAfter(text[i+len(sub):], sub) {
			return true
		}
		from = i + 1
	}
}

func isWord(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

func isDigit(b byte) bool { return b >= '0' && b <= '9' }

func boundaryBefore(before, sub string) bool {
	r, n := utf8.DecodeLastRuneInString(before)
	if n == 0 {
		return true
	}
	if isWord(r) {
		return false
	}
	// "1.25" e "500.000" são um número só.
	return !(isDigit(sub[0]) && (r == '.' || r == ',') && len(before) > 1 && isDigit(before[len(before)-2]))
}

// O fim só é exigido quando sub termina em número, para aceitar radicais como "nao encontr".
func boundaryAfter(after, sub string) bool {
	if !isDigit(sub[len(sub)-1]) || after == "" {
		return true
	}
	if r, _ := utf8.DecodeRuneInString(after); isWord(r) {
		return false
	}
	return !((after[0] == '.' || after[0] == ',') && len(after) > 1 && isDigit(after[1]))
}
