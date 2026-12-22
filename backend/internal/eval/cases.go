package eval

// Case é uma pergunta com gabarito: a resposta certa é conhecida antes de perguntar.
type Case struct {
	Facts     [][]string
	Forbidden []string
	Tools     []string
}
