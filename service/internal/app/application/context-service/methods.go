package context_service

import "word/internal/app/domain/token"

func (svc *ContextService) FilterLongContexts(contexts []token.Context, maxLen int) []int64 {
	var ids []int64

	for _, context := range contexts {
		if len([]rune(context.Text)) >= maxLen {
			ids = append(ids, context.Index)
		}
	}
	return ids
}

func (svc *ContextService) FilterShortContexts(contexts []token.Context, minLen int) []int64 {
	var ids []int64

	for _, context := range contexts {
		if len([]rune(context.Text)) < minLen {
			ids = append(ids, context.Index)
		}
	}
	return ids
}

func (svc *ContextService) FilterSuspiciousContexts(contexts []token.Context) []int64 {
	var ids []int64

	for _, context := range contexts {
		for _, r := range context.Text {
			if _, ok := suspiciousRunes[r]; ok {
				ids = append(ids, context.Index)
				break
			}
		}
	}

	return ids
}
