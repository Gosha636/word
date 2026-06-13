package core_provider

type textDTO struct {
	Text string `json:"text"`
}

type lemmasDTO struct {
	Lemmas []string `json:"lemmas"`
}

type embeddingDTO struct {
	Embedding []float64 `json:"embedding"`
}
