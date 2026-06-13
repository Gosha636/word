package token_service

import (
	"math/rand"
	"sort"
	"word/internal/app/domain/token"
	"word/internal/app/domain/topic"
	"word/internal/app/domain/word"
)

func (svc *TokenService) FilterByAllowedPOS(tokens []token.Token, allowedPOS []string) []token.Token {
	allowedSet := make(map[string]struct{}, len(allowedPOS))

	for _, pos := range allowedPOS {
		allowedSet[pos] = struct{}{}
	}

	filtered := make([]token.Token, 0, len(tokens))
	for _, _token := range tokens {
		_, ok := allowedSet[_token.Pos]

		if ok {
			filtered = append(filtered, _token)
		}
	}

	return filtered
}

func (svc *TokenService) RemoveWithLabel(tokens []token.Token) []token.Token {
	filtered := make([]token.Token, 0, len(tokens))

	for _, _token := range tokens {
		if !_token.Label.HasValue() {
			filtered = append(filtered, _token)
		}
	}

	return filtered
}

func (svc *TokenService) RemoveWithPosPROPN(tokens []token.Token) []token.Token {
	filtered := make([]token.Token, 0, len(tokens))

	for _, _token := range tokens {
		if _token.Pos != "PROPN" {
			filtered = append(filtered, _token)
		}
	}

	return filtered
}

func (svc *TokenService) SortByPopular(tokens []token.Token) []token.Token {
	freq := make(map[string]int)

	for _, _token := range tokens {
		freq[_token.Lemma]++
	}

	sortedTokens := make([]token.Token, len(tokens))
	copy(sortedTokens, tokens)

	sort.SliceStable(sortedTokens, func(i, j int) bool {
		return freq[sortedTokens[i].Lemma] > freq[sortedTokens[j].Lemma]
	})

	return sortedTokens
}

func (svc *TokenService) UniqueByLemma(tokens []token.Token) []token.Token {
	seenTokens := make(map[string]struct{}, len(tokens))
	seenContexts := make(map[int64]struct{})

	uniqueTokens := make([]token.Token, 0, len(tokens))
	groupsLemma := groupByLemma(tokens)

	for _, _token := range tokens {
		_, ok := seenTokens[_token.Lemma]

		if !ok {
			seenTokens[_token.Lemma] = struct{}{}

			uniqueToken := _token

			for _, t := range groupsLemma[_token.Lemma] {
				_, ok := seenContexts[t.ContextIndex]

				if !ok {
					seenContexts[t.ContextIndex] = struct{}{}
					uniqueToken = t

					break
				}
			}

			uniqueTokens = append(uniqueTokens, uniqueToken)
		}
	}

	return uniqueTokens
}

func groupByLemma(tokens []token.Token) map[string][]token.Token {
	result := make(map[string][]token.Token, len(tokens))
	for _, t := range tokens {
		result[t.Lemma] = append(result[t.Lemma], t)
	}
	return result
}

func (svc *TokenService) Randomize(tokens []token.Token) []token.Token {
	if len(tokens) == 0 {
		return tokens
	}

	n := len(tokens)

	randomized := make([]token.Token, n)
	copy(randomized, tokens)

	for i := n - 1; i > 0; i-- {
		j := rand.Intn(i + 1)

		randomized[i], randomized[j] = randomized[j], randomized[i]
	}

	return randomized
}

func (svc *TokenService) KeepAndFillPercentiles(tokens []token.Token, words []word.Word) []token.Token {
	wordMap := make(map[string]word.Word, len(words))
	for _, w := range words {
		wordMap[w.Lemma] = w
	}

	var result []token.Token
	for _, t := range tokens {
		if w, ok := wordMap[t.Lemma]; ok {
			t.GlobalFreqPercentile = w.GlobalFreqPercentile
			t.LocalFreqPercentile = w.LocalFreqPercentile
			result = append(result, t)
		}
	}

	return result
}

func (svc *TokenService) KeepAndFillScore(tokens []token.Token, topics []topic.TokenWithScore) []token.Token {
	topicMap := make(map[string]topic.TokenWithScore, len(topics))
	for _, w := range topics {
		topicMap[w.Lemma] = w
	}

	var result []token.Token
	for _, t := range tokens {
		if w, ok := topicMap[t.Lemma]; ok {
			t.Similarity = w.Similarity

			result = append(result, t)
		}
	}

	return result
}

func (svc *TokenService) RemoveByContextIndexes(tokens []token.Token, indexes []int64) []token.Token {
	indexSet := make(map[int64]struct{}, len(indexes))
	for _, idx := range indexes {
		indexSet[idx] = struct{}{}
	}

	var result []token.Token
	for _, t := range tokens {
		_, ok := indexSet[t.ContextIndex]

		if !ok {
			result = append(result, t)
		}
	}

	return result
}

func (svc *TokenService) RemoveByLang(tokens []token.Token, lang string) []token.Token {
	result := make([]token.Token, 0, len(tokens))

	for _, _token := range tokens {
		if _token.Lang == lang {
			result = append(result, _token)
		}
	}

	return result
}

func (svc *TokenService) RemoveByLemma(tokens []token.Token, lemmas []string) []token.Token {
	lemmasToRemove := make(map[string]struct{}, len(lemmas))
	for _, lemma := range lemmas {
		lemmasToRemove[lemma] = struct{}{}
	}

	var result []token.Token
	for _, t := range tokens {
		_, ok := lemmasToRemove[t.Lemma]
		if !ok {
			result = append(result, t)
		}
	}

	return result
}

func (svc *TokenService) ToWordsWithContext(tokens []token.Token, contexts []token.Context) []word.Word {
	contextMap := make(map[int64]string, len(contexts))
	for _, ctx := range contexts {
		contextMap[ctx.Index] = ctx.Text
	}

	words := make([]word.Word, 0, len(tokens))
	for _, _token := range tokens {
		contextText, _ := contextMap[_token.ContextIndex]

		_word := _token.ToWord()
		_word.Context = contextText

		words = append(words, _word)
	}

	return words
}

func (svc *TokenService) ToWords(tokens []token.Token) []word.Word {
	words := make([]word.Word, 0, len(tokens))

	for _, _token := range tokens {
		_word := _token.ToWord()

		words = append(words, _word)
	}

	return words
}
