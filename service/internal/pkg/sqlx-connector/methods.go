package sqlx_connector

import (
	"context"
	"fmt"
	"time"
	"word/internal/pkg/helpers"
	"word/internal/pkg/repohelpers"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

func (s *SQLXConnector) Sqlx() *sqlx.DB {
	connectingString, connectedString := s.getLogString()

	s.logger.WriteInfo(connectingString, helpers.GetFunctionName())

	connectionString := repohelpers.GetConnectionString(s.config.Type, s.config.Host, s.config.Port, s.config.User, s.config.Password, s.config.Name)

	db, err := sqlx.Open(s.config.Type, connectionString)
	if err != nil {
		s.logger.WriteFatal(err.Error(), helpers.GetFunctionName())
	}

	s.applyDBConfig(db)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = db.PingContext(ctx)
	if err != nil {
		s.logger.WriteFatal(err.Error(), helpers.GetFunctionName())
	}

	s.logger.WriteInfo(connectedString, helpers.GetFunctionName())

	return db
}

func (s *SQLXConnector) applyDBConfig(db *sqlx.DB) {
	if s.config.MaxOpenConns != nil {
		db.SetMaxOpenConns(*s.config.MaxOpenConns)
	}

	if s.config.MaxIdleConns != nil {
		db.SetMaxIdleConns(*s.config.MaxIdleConns)
	}

	if s.config.ConnMaxIdleTime != nil {
		db.SetConnMaxIdleTime(*s.config.ConnMaxIdleTime)
	}

	if s.config.ConnMaxLifetime != nil {
		db.SetConnMaxLifetime(*s.config.ConnMaxLifetime)
	}
}

func (s *SQLXConnector) getLogString() (connectingString, connectedString string) {
	currentHostString := fmt.Sprintf("db Host: [%s:%s].", s.config.Host, s.config.Port)

	connectingString = currentHostString + " Подключение..."
	connectedString = currentHostString + " Подключено!"

	return connectingString, connectedString
}
