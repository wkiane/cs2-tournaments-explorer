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
// shortcut: compara texto, não entende a frase. Ficam de fora: negação ("não foi 3x1" passa), fatos não
// ligados entre si (qual prêmio é de qual time), tabela com placar em colunas e números por extenso.
// Quando isso pesar, o próximo passo é usar um LLM como juiz.
func Score(c Case, reply string) (bool, []string) {
	text := normalize(reply)
	found := func(s string) bool { return matches(text, s) }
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

// Um item que começa com "re:" é regex sobre o texto já normalizado (minúsculo e sem acento).
const rePrefix = "re:"

// matches aceita texto literal, radical ("nao encontr*") ou regex. A regex já foi validada na carga.
func matches(text, item string) bool {
	if expr, ok := strings.CutPrefix(item, rePrefix); ok {
		return regexp.MustCompile(expr).MatchString(text)
	}
	stem, isStem := strings.CutSuffix(item, "*") // antes de normalizar, que apaga o "*"
	return contains(text, normalize(stem), isStem)
}

// ToolsOK mede o caminho (qual ferramenta o modelo usou), separado do resultado.
func ToolsOK(c Case, calls []agent.ToolCall) bool {
	return slices.ContainsFunc(calls, func(tc agent.ToolCall) bool { return slices.Contains(c.Tools, tc.Name) })
}

// Normalizar evita reprovar resposta certa só por causa do jeito de escrever.
var plain = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e", "í", "i",
	"ó", "o", "ô", "o", "õ", "o", "ú", "u", "ü", "u", "ç", "c",
	"*", "", "_", "", "`", "", "×", "x",
	// hífens, menos e espaços especiais que os modelos usam e parecem iguais na tela
	"–", "-", "—", "-", "\u2010", "-", "\u2011", "-", "\u2212", "-",
	"\u00a0", " ", "\u2009", " ", "\u202f", " ",
)

// "3 x 1", "3-1", "3 a 1" e "3 mapas a 1" viram "3x1". O \b impede que o 2 de "dust2 - 13" conte como placar,
// e só espaço (não quebra de linha) pode separar, para não juntar itens de uma lista.
var scoreRe = regexp.MustCompile(`\b(\d+) *(?:x|-|a|mapas? a) *(\d+)\b`)

// "500.000,00" é o mesmo que "500.000".
var centsRe = regexp.MustCompile(`([.,]\d{3})[.,]00\b`)

func normalize(s string) string {
	s = centsRe.ReplaceAllString(plain.Replace(strings.ToLower(s)), "$1")
	return scoreRe.ReplaceAllString(s, "${1}x${2}")
}

// contains procura sub em text sem aceitar pedaços: "2" não está em "12", "fut" não está em "futuro".
// Com stem, o fim fica livre: "nao inclu" casa com "nao incluem".
func contains(text, sub string, stem bool) bool {
	if sub == "" {
		return false
	}
	for from := 0; ; {
		i := strings.Index(text[from:], sub)
		if i < 0 {
			return false
		}
		i += from
		if boundaryBefore(text[:i], sub) && (stem || boundaryAfter(text[i+len(sub):], sub)) {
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

// Só há o que checar quando sub termina em letra ou número ("100%" já termina sozinho).
func boundaryAfter(after, sub string) bool {
	last, _ := utf8.DecodeLastRuneInString(sub)
	if !isWord(last) || after == "" {
		return true
	}
	if r, _ := utf8.DecodeRuneInString(after); isWord(r) {
		return false
	}
	return !(unicode.IsDigit(last) && (after[0] == '.' || after[0] == ',') && len(after) > 1 && isDigit(after[1]))
}
