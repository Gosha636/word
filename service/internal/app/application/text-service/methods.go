package text_service

import (
	"context"
	"fmt"
	"word/internal/app/domain/text"
	"word/internal/app/domain/token"
	"word/internal/app/domain/topic"
	"word/internal/app/domain/word"
	"word/internal/pkg/nullable"
)

func (svc *TextService) GetWordsFreq(ctx context.Context, text text.Text) ([]word.Freq, error) {
	tokens, err := svc.coreProvider.GetTokens(ctx, preprocessText(text.Text))
	if err != nil {
		return nil, err
	}

	words := svc.tokenService.ToWords(tokens.Tokens)

	wordsFreq := word.WordsToFreq(words)

	return wordsFreq, nil
}

func (svc *TextService) GetWords(ctx context.Context, filter word.FromTextFilter) ([]word.Word, error) {
	tokensWithContext, err := svc.coreProvider.GetTokenWithContext(ctx, preprocessText(filter.Text))
	if err != nil {
		return nil, err
	}

	tokenPipeline := svc.getWordsTokenPipeline(ctx, filter, tokensWithContext)

	tokens, err := tokenPipeline.Run()
	if err != nil {
		return nil, err
	}

	words := svc.tokenService.ToWordsWithContext(tokens, tokensWithContext.Contexts)

	return words, nil
}

func (svc *TextService) filterTokensByPOS(tokens []token.Token, pos []string) []token.Token {
	if len(pos) == 0 {
		return tokens
	}

	tokens = svc.tokenService.FilterByAllowedPOS(tokens, pos)

	fmt.Println("filterTokensByPOS", len(tokens))

	return tokens
}

func (svc *TextService) filterTokensByFreq(ctx context.Context, tokens []token.Token, FreqPercentiles word.FreqPercentiles) ([]token.Token, error) {
	words := svc.tokenService.ToWords(tokens)

	wordsFreq := word.WordsToFreq(words)

	filter := word.FreqFilter{
		Words:           wordsFreq,
		FreqPercentiles: FreqPercentiles,
	}

	words, err := svc.wordRepository.GetWordsByFreq(ctx, filter)
	if err != nil {
		return nil, err
	}

	tokens = svc.tokenService.KeepAndFillPercentiles(tokens, words)

	fmt.Println("filterTokensByFreq", len(tokens))
	return tokens, nil
}

func (svc *TextService) removeTokensByLang(tokens []token.Token, lang nullable.String) []token.Token {
	if !lang.HasValue() {
		return tokens
	}

	removedTokens := svc.tokenService.RemoveByLang(tokens, lang.GetValue())

	fmt.Println("removeTokensByLang", len(removedTokens))

	return removedTokens
}

func (svc *TextService) removeLongContexts(tokens []token.Token, contexts []token.Context) []token.Token {
	contextIndexes := svc.contextService.FilterLongContexts(contexts, token.MaxContextLen)

	removedTokens := svc.tokenService.RemoveByContextIndexes(tokens, contextIndexes)

	fmt.Println("removeLongContexts", len(removedTokens))

	return removedTokens
}

func (svc *TextService) removeShortContexts(tokens []token.Token, contexts []token.Context) []token.Token {
	contextIndexes := svc.contextService.FilterShortContexts(contexts, token.MinContextLen)

	removedTokens := svc.tokenService.RemoveByContextIndexes(tokens, contextIndexes)

	fmt.Println("removeShortContexts", len(removedTokens))

	return removedTokens
}

func (svc *TextService) removeSuspiciousContexts(tokens []token.Token, contexts []token.Context) []token.Token {
	contextIndexes := svc.contextService.FilterSuspiciousContexts(contexts)

	removedTokens := svc.tokenService.RemoveByContextIndexes(tokens, contextIndexes)

	fmt.Println("removeSuspiciousContexts", len(removedTokens))

	return removedTokens
}

func (svc *TextService) keepTokensByTopics(ctx context.Context, tokens []token.Token, filter word.FromTextFilterParameters) ([]token.Token, error) {
	if len(filter.TopicParameters.Embedding) == 0 {
		return tokens, nil
	}

	topicFilter := tokensToTopicFilter(tokens, filter.TopicParameters)

	topicFiltered, err := svc.coreProvider.FilterByTopic(ctx, topicFilter)
	if err != nil {
		return nil, err
	}

	var keepTokens []token.Token

	switch filter.TopicParameters.IsExclude {
	case true:
		keepTokens = svc.tokenService.KeepAndFillScore(tokens, topicFiltered.Failed)
	default:
		keepTokens = svc.tokenService.KeepAndFillScore(tokens, topicFiltered.Passed)
	}

	fmt.Println("keepTokensByTopics", len(keepTokens))

	return keepTokens, nil
}

func (svc *TextService) removeByExcludeLemmas(tokens []token.Token, lemmas []string) []token.Token {
	removedTokens := svc.tokenService.RemoveByLemma(tokens, lemmas)

	fmt.Println("removeByExcludeLemmas", len(removedTokens))

	return removedTokens
}

func limitTokens(tokens []token.Token, limit int) []token.Token {
	if limit > len(tokens) {
		limit = len(tokens)
	}
	tokens = tokens[:limit]

	return tokens
}

func tokensToTopicFilter(tokens []token.Token, parameters word.TopicParameters) topic.Filter {
	lemmas := make([]string, 0, len(tokens))

	for _, _token := range tokens {
		lemmas = append(lemmas, _token.Lemma)
	}

	topicThreshold := topic.DefaultThreshold
	if parameters.Threshold.HasValue() {
		topicThreshold = parameters.Threshold.GetValue()
	}

	topicFilter := topic.Filter{
		Lemmas:    lemmas,
		Embedding: parameters.Embedding,
		Threshold: topicThreshold,
	}

	return topicFilter
}
