package token

import "word/internal/app/domain/word"

func (t *Token) ToWord() word.Word {
	_word := word.Word{
		Lemma:                t.Lemma,
		Pos:                  t.Pos,
		Lang:                 t.Lang,
		Original:             t.Original,
		Similarity:           t.Similarity,
		GlobalFreqPercentile: t.GlobalFreqPercentile,
		LocalFreqPercentile:  t.LocalFreqPercentile,
	}

	return _word
}
