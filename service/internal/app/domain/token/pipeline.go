package token

type Step func([]Token) ([]Token, error)

type Pipeline struct {
	tokens []Token
	steps  []Step
}

func NewPipeline(tokens []Token) *Pipeline {
	return &Pipeline{tokens: tokens, steps: []Step{}}
}

func Wrap(f func([]Token) []Token) Step {
	return func(t []Token) ([]Token, error) { return f(t), nil }
}

func (p *Pipeline) AppendSteps(steps []Step) *Pipeline {
	p.steps = append(p.steps, steps...)

	return p
}

func (p *Pipeline) Run() ([]Token, error) {
	tokens := p.tokens
	var err error
	for _, step := range p.steps {
		tokens, err = step(tokens)
		if err != nil {
			return nil, err
		}
	}
	return tokens, nil
}
