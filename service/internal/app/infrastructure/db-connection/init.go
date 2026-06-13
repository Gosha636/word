package db_connection

import (
	"github.com/jmoiron/sqlx"
	"word/internal/app/domain/config"
	"word/internal/pkg/interfaces"
	sqlx_connector "word/internal/pkg/sqlx-connector"
)

func New(l interfaces.Logger, cfg config.DBConnection) *sqlx.DB {
	sqlxConnectorConfig := sqlx_connector.Config{
		Type:     cfg.Type,
		Host:     cfg.Host,
		Port:     cfg.Port,
		User:     cfg.User,
		Password: cfg.Password,
		Name:     cfg.Name,
	}

	sqlxConnector := sqlx_connector.New(l, sqlxConnectorConfig)

	db := sqlxConnector.Sqlx()

	return db
}
