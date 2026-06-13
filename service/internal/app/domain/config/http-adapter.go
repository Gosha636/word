package config

import (
	"time"
	http_server "word/internal/pkg/http-server"
)

type HttpAdapter struct {
	Server http_server.Config `yaml:"server"`
	Router Router             `yaml:"router"`
}

type Router struct {
	Shutdown shutdown `yaml:"shutdown"`
	Timeout  timeout  `yaml:"timeout"`
}

type shutdown struct {
	Duration time.Duration `yaml:"duration"`
}

type timeout struct {
	Duration time.Duration `yaml:"duration"`
}
