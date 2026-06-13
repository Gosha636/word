package sqlx_connector

import "time"

type Config struct {
	Type            string
	Host            string
	Port            string
	User            string
	Password        string
	Name            string
	MaxOpenConns    *int
	MaxIdleConns    *int
	ConnMaxLifetime *time.Duration
	ConnMaxIdleTime *time.Duration
}
