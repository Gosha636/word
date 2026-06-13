package word_repository

import (
	"database/sql"
	"word/internal/app/domain/word"
)

type wordDTO struct {
	Word     sql.NullString  `db:"word"`
	Pos      sql.NullString  `db:"pos"`
	LangCode sql.NullString  `db:"lang_code"`
	PLocal   sql.NullFloat64 `db:"p_local"`
	PGlobal  sql.NullFloat64 `db:"p_global"`
}

func (dto *wordDTO) toEntity() word.Word {
	return word.Word{
		Lemma:                dto.Word.String,
		Pos:                  dto.Pos.String,
		Lang:                 dto.LangCode.String,
		LocalFreqPercentile:  dto.PLocal.Float64,
		GlobalFreqPercentile: dto.PGlobal.Float64,
	}
}
