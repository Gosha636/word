package word_repository

import (
	"context"
	"time"
	"word/internal/app/domain/word"
)

func (repo *WordRepository) GetWordsByFreq(ctx context.Context, filter word.FreqFilter) ([]word.Word, error) {
	queryString, err := repo.queryGetWordsByFreq(filter)
	if err != nil {
		return nil, err
	}

	var dtos []wordDTO

	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	err = repo.DB.SelectContext(ctx, &dtos, queryString)
	if err != nil {
		return nil, err
	}

	words := make([]word.Word, 0, len(dtos))

	for _, dto := range dtos {
		words = append(words, dto.toEntity())
	}

	return words, nil
}

func (repo *WordRepository) InsertWordsFreq(ctx context.Context, wordsFreq []word.Freq) error {
	queryString, err := repo.queryInsertWordsFreq(wordsFreq)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	_, err = repo.DB.ExecContext(ctx, queryString)
	if err != nil {
		return err
	}

	return nil
}
