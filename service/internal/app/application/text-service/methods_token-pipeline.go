package text_service

import (
	"context"
	"word/internal/app/domain/token"
	"word/internal/app/domain/word"
)

func (svc *TextService) getWordsTokenPipeline(ctx context.Context, filter word.FromTextFilter, twc token.TokensWithContext) *token.Pipeline {
	pipeline := token.NewPipeline(twc.Tokens).
		AppendSteps(svc.buildPreFilters(ctx, filter)).
		AppendSteps(svc.buildContextFilters(twc)).
		AppendSteps(svc.buildPostFilters(ctx, filter))

	return pipeline
}

func (svc *TextService) buildPreFilters(ctx context.Context, filter word.FromTextFilter) []token.Step {
	return []token.Step{
		token.Wrap(func(tokens []token.Token) []token.Token {
			return svc.tokenService.RemoveWithLabel(tokens)
		}),
		token.Wrap(func(tokens []token.Token) []token.Token {
			return svc.tokenService.RemoveWithPosPROPN(tokens)
		}),
		token.Wrap(func(tokens []token.Token) []token.Token {
			return svc.filterTokensByPOS(tokens, filter.Parameters.POS)
		}),
		func(tokens []token.Token) ([]token.Token, error) {
			return svc.filterTokensByFreq(ctx, tokens, filter.Parameters.FreqParameters)
		},
		token.Wrap(func(tokens []token.Token) []token.Token {
			return svc.removeTokensByLang(tokens, filter.Parameters.WordLang)
		}),
		token.Wrap(func(tokens []token.Token) []token.Token {
			return svc.removeByExcludeLemmas(tokens, filter.Parameters.ExcludeLemmas)
		}),
	}
}

func (svc *TextService) buildContextFilters(twc token.TokensWithContext) []token.Step {
	return []token.Step{
		token.Wrap(func(tokens []token.Token) []token.Token {
			return svc.removeLongContexts(tokens, twc.Contexts)
		}),
		token.Wrap(func(tokens []token.Token) []token.Token {
			return svc.removeShortContexts(tokens, twc.Contexts)
		}),
		token.Wrap(func(tokens []token.Token) []token.Token {
			return svc.removeSuspiciousContexts(tokens, twc.Contexts)
		}),
	}
}

func (svc *TextService) buildPostFilters(ctx context.Context, filter word.FromTextFilter) []token.Step {
	return []token.Step{
		token.Wrap(func(tokens []token.Token) []token.Token {
			return svc.tokenService.SortByPopular(tokens)
		}),
		token.Wrap(func(tokens []token.Token) []token.Token {
			return svc.tokenService.UniqueByLemma(tokens)
		}),
		func(tokens []token.Token) ([]token.Token, error) {
			return svc.keepTokensByTopics(ctx, tokens, filter.Parameters)
		},
		token.Wrap(func(tokens []token.Token) []token.Token {
			return limitTokens(tokens, int(filter.Parameters.WordsLimit))
		}),
	}
}
