package api_service

import (
	"context"
	"word/internal/app/domain/progress"
	"word/internal/app/domain/text"
	"word/internal/app/domain/word"
)

func (svc *ApiService) GetWordsFromText(ctx context.Context, filter word.FromTextFilter) ([]word.Word, error) {
	words, err := svc.textService.GetWords(ctx, filter)
	if err != nil {
		return nil, err
	}

	return words, nil
}

func (svc *ApiService) InsertWordsFreq(ctx context.Context, text text.Text) error {
	wordsFreq, err := svc.textService.GetWordsFreq(ctx, text)
	if err != nil {
		return err
	}

	err = svc.wordRepository.InsertWordsFreq(ctx, wordsFreq)
	if err != nil {
		return err
	}

	return nil
}

func (svc *ApiService) GetWordsFromTextParametersByProgress(ctx context.Context, prog progress.Progress) (word.FromTextFilterParameters, error) {
	parameters, err := svc.progressService.WordsFromTextParameters(ctx, prog)
	if err != nil {
		return word.FromTextFilterParameters{}, err
	}

	return parameters, nil
}
