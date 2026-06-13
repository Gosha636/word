package topic

type Filter struct {
	Lemmas    []string  `json:"lemmas"`
	Embedding []float64 `json:"embedding"`
	Threshold float64   `json:"threshold"`
}

type Filtered struct {
	Passed []TokenWithScore `json:"passed"`
	Failed []TokenWithScore `json:"failed"`
}

type TokenWithScore struct {
	Lemma      string  `json:"lemma"`
	Similarity float64 `json:"similarity"`
}
