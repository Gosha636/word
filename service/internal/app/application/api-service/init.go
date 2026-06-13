package api_service

import (
	"context"
	"word/internal/app/domain/progress"
	"word/internal/app/domain/text"
	"word/internal/app/domain/word"
	"word/internal/pkg/interfaces"
)

type ApiService struct {
	logger          interfaces.Logger
	wordRepository  wordRepository
	textService     textService
	progressService progressService
}

type wordRepository interface {
	InsertWordsFreq(ctx context.Context, wordsFreq []word.Freq) error
}

type textService interface {
	GetWordsFreq(ctx context.Context, text text.Text) ([]word.Freq, error)
	GetWords(ctx context.Context, filter word.FromTextFilter) ([]word.Word, error)
}

type progressService interface {
	WordsFromTextParameters(ctx context.Context, prog progress.Progress) (word.FromTextFilterParameters, error)
}

func New(l interfaces.Logger,
	wordRepository wordRepository,
	textService textService,
	progressService progressService,
) *ApiService {
	return &ApiService{
		logger:          l,
		wordRepository:  wordRepository,
		textService:     textService,
		progressService: progressService,
	}
}
