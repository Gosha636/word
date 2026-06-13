package sqlx_connector

import (
	"word/internal/pkg/interfaces"
)

type SQLXConnector struct {
	config Config
	logger interfaces.Logger
}

func New(l interfaces.Logger, cfg Config) *SQLXConnector {
	return &SQLXConnector{
		logger: l,
		config: cfg,
	}
}
