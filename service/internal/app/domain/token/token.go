package token

import "word/internal/pkg/nullable"

type TokensWithContext struct {
	Tokens   []Token   `json:"tokens"`
	Contexts []Context `json:"contexts"`
	Lang     string    `json:"lang"`
}

type Tokens struct {
	Tokens []Token `json:"tokens"`
	Lang   string  `json:"lang"`
}

type Token struct {
	Lemma                string          `json:"lemma"`
	Pos                  string          `json:"pos"`
	Original             string          `json:"original"`
	ContextIndex         int64           `json:"context_index"`
	Label                nullable.String `json:"label"`
	Lang                 string          `json:"lang"`
	Similarity           float64         `json:"similarity"`
	GlobalFreqPercentile float64         `json:"global_freq_percentile"`
	LocalFreqPercentile  float64         `json:"local_freq_percentile"`
}

type Context struct {
	Index int64  `json:"index"`
	Text  string `json:"text"`
}
