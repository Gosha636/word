package context_service

import "word/internal/pkg/interfaces"

type ContextService struct {
	logger interfaces.Logger
}

func New(l interfaces.Logger,
) *ContextService {
	return &ContextService{
		logger: l,
	}
}
