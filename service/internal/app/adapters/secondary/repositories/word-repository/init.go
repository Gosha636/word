package word_repository

import (
	"github.com/jmoiron/sqlx"
	"word/internal/app/domain/config"
	"word/internal/pkg/interfaces"
)

type WordRepository struct {
	logger interfaces.Logger
	DB     *sqlx.DB
	config config.Repository
}

func New(l interfaces.Logger, db *sqlx.DB, config config.Repository) *WordRepository {
	return &WordRepository{
		logger: l,
		DB:     db,
		config: config,
	}
}
