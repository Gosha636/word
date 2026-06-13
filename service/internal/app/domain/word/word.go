package word

import "word/internal/pkg/nullable"

type Word struct {
	Lemma                string  `json:"lemma"`
	Pos                  string  `json:"pos"`
	Lang                 string  `json:"lang"`
	Original             string  `json:"original"`
	Context              string  `json:"context"`
	Similarity           float64 `json:"similarity"`
	GlobalFreqPercentile float64 `json:"global_freq_percentile"`
	LocalFreqPercentile  float64 `json:"local_freq_percentile"`
}

type Freq struct {
	LangCode string `json:"lang_code"`
	Word     string `json:"word"`
	Pos      string `json:"pos"`
	Count    int64  `json:"count"`
}

type FreqFilter struct {
	Words           []Freq          `json:"words"`
	FreqPercentiles FreqPercentiles `json:"freq_percentiles"`
}

type FromTextFilter struct {
	Text       string                   `json:"text"`
	Parameters FromTextFilterParameters `json:"parameters"`
}

type FromTextFilterParameters struct {
	WordsLimit      int64           `json:"words_limit"`
	FreqParameters  FreqPercentiles `json:"freq_parameters"`
	TopicParameters TopicParameters `json:"topic_parameters"`
	POS             []string        `json:"pos"`
	ExcludeLemmas   []string        `json:"exclude_lemmas"`
	WordLang        nullable.String `json:"word_lang"`
}

type FreqPercentiles struct {
	LocalMin  float64 `json:"local_min"`
	LocalMax  float64 `json:"local_max"`
	GlobalMin float64 `json:"global_min"`
	GlobalMax float64 `json:"global_max"`
}

type TopicParameters struct {
	Embedding []float64        `json:"embedding"`
	IsExclude bool             `json:"is_exclude"`
	Threshold nullable.Float64 `json:"threshold"`
}
