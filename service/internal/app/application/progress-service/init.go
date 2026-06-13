package progress_service

import (
	"context"
	"word/internal/pkg/interfaces"
)

type ProgressService struct {
	logger       interfaces.Logger
	coreProvider coreProvider
}

type coreProvider interface {
	EmbeddingByLemmas(ctx context.Context, lemmas []string) ([]float64, error)
}

func New(l interfaces.Logger,
	coreProvider coreProvider,
) *ProgressService {
	return &ProgressService{
		logger:       l,
		coreProvider: coreProvider,
	}
}
