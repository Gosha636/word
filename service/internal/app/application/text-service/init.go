package text_service

import (
	"context"
	"word/internal/app/domain/token"
	"word/internal/app/domain/topic"
	"word/internal/app/domain/word"
	"word/internal/pkg/interfaces"
)

type TextService struct {
	logger         interfaces.Logger
	coreProvider   coreProvider
	wordRepository wordRepository
	tokenService   tokenService
	contextService contextService
}

type coreProvider interface {
	GetTokenWithContext(ctx context.Context, text string) (token.TokensWithContext, error)
	GetTokens(ctx context.Context, text string) (token.Tokens, error)
	FilterByTopic(ctx context.Context, filter topic.Filter) (topic.Filtered, error)
}

type wordRepository interface {
	GetWordsByFreq(ctx context.Context, filter word.FreqFilter) ([]word.Word, error)
}

type tokenService interface {
	FilterByAllowedPOS(tokens []token.Token, allowedPOS []string) []token.Token
	SortByPopular(tokens []token.Token) []token.Token
	UniqueByLemma(tokens []token.Token) []token.Token
	Randomize(tokens []token.Token) []token.Token
	RemoveByContextIndexes(tokens []token.Token, indexes []int64) []token.Token
	RemoveByLang(tokens []token.Token, lang string) []token.Token
	RemoveWithPosPROPN(tokens []token.Token) []token.Token
	RemoveWithLabel(tokens []token.Token) []token.Token
	RemoveByLemma(tokens []token.Token, lemmas []string) []token.Token
	ToWordsWithContext(tokens []token.Token, contexts []token.Context) []word.Word
	ToWords(tokens []token.Token) []word.Word
	KeepAndFillPercentiles(tokens []token.Token, words []word.Word) []token.Token
	KeepAndFillScore(tokens []token.Token, topics []topic.TokenWithScore) []token.Token
}

type contextService interface {
	FilterLongContexts(contexts []token.Context, maxLen int) []int64
	FilterShortContexts(contexts []token.Context, minLen int) []int64
	FilterSuspiciousContexts(contexts []token.Context) []int64
}

func New(l interfaces.Logger,
	coreProvider coreProvider,
	wordRepository wordRepository,
	tokensService tokenService,
	contextService contextService,
) *TextService {
	return &TextService{
		logger:         l,
		coreProvider:   coreProvider,
		wordRepository: wordRepository,
		tokenService:   tokensService,
		contextService: contextService,
	}
}
