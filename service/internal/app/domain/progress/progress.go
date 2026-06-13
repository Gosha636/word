package progress

import "word/internal/app/domain/word"

type Progress struct {
	Known   []IterationProgress `json:"known"`
	Unknown []IterationProgress `json:"unknown"`
}

type IterationProgress struct {
	Iteration int64       `json:"iteration"`
	Words     []word.Word `json:"words"`
}
