package word_repository

import (
	"encoding/json"
	"word/internal/app/domain/word"
	"word/internal/pkg/repohelpers"
)

func (repo *WordRepository) queryGetWordsByFreq(filter word.FreqFilter) (string, error) {
	wordsJSON, err := json.Marshal(filter.Words)
	if err != nil {
		return "", err
	}

	queryBuilder := repohelpers.
		CreateQueryBuilder(repo.config.Type, repo.config.Name).
		ForProcedure(repo.config.Procedures["GetWordsByFreq"]).
		AddParameter("_words", string(wordsJSON)).
		AddParameter("_p_local_min", filter.FreqPercentiles.LocalMin).
		AddParameter("_p_local_max", filter.FreqPercentiles.LocalMax).
		AddParameter("_p_global_min", filter.FreqPercentiles.GlobalMin).
		AddParameter("_p_global_max", filter.FreqPercentiles.GlobalMax)

	return queryBuilder.Build(), nil
}

func (repo *WordRepository) queryInsertWordsFreq(wordsFreq []word.Freq) (string, error) {
	wordsFreqJSON, err := json.Marshal(wordsFreq)
	if err != nil {
		return "", err
	}

	queryBuilder := repohelpers.
		CreateQueryBuilder(repo.config.Type, repo.config.Name).
		ForProcedure(repo.config.Procedures["InsertWordsFreq"]).
		AddParameter("_words", string(wordsFreqJSON))

	return queryBuilder.Build(), nil
}

func (repo *WordRepository) queryGetPresetTopics(names []string) string {
	queryBuilder := repohelpers.
		CreateQueryBuilder(repo.config.Type, repo.config.Name).
		ForProcedure(repo.config.Procedures["GetPresetTopics"]).
		AddParameter("_names", repohelpers.ArrayToSQLFormat(names))

	return queryBuilder.Build()
}
