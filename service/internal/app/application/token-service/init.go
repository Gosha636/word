package token_service

import "word/internal/pkg/interfaces"

type TokenService struct {
	logger interfaces.Logger
}

func New(l interfaces.Logger,
) *TokenService {
	return &TokenService{
		logger: l,
	}
}
