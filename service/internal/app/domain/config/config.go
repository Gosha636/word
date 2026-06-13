package config

import providerhelpers "word/internal/pkg/provider-helpers"

type Config struct {
	Application    Application    `yaml:"application"`
	Infrastructure Infrastructure `yaml:"infrastructure"`
	Adapters       Adapters       `yaml:"adapters"`
}

type Application struct {
	Name    string `yaml:"name"`
	Version string `yaml:"version"`
}

type Infrastructure struct {
	WordDBConnection DBConnection `env-prefix:"WORD_"      yaml:"word_db_connection"`
}

type DBConnection struct {
	Type     string `yaml:"type"`
	Host     string `env:"DB_HOST"     yaml:"host"`
	Port     string `env:"DB_PORT"     yaml:"port"`
	User     string `env:"DB_USER"     yaml:"user"`
	Password string `env:"DB_PASSWORD" yaml:"password"`
	Name     string `yaml:"name"`
}

type Adapters struct {
	Primary   Primary   `yaml:"primary"`
	Secondary Secondary `yaml:"secondary"`
}

type Primary struct {
	HttpAdapter HttpAdapter `yaml:"http_adapter"`
}

type Secondary struct {
	Repositories Repositories `yaml:"repositories"`
	Providers    Providers    `yaml:"providers"`
}

type Repositories struct {
	Word Repository `yaml:"word"`
}

type Repository struct {
	Type       string            `yaml:"type"`
	Name       string            `yaml:"name"`
	Procedures map[string]string `yaml:"procedures"`
}

type Providers struct {
	CoreProvider CoreProvider `yaml:"core_provider"`
}

type CoreProvider struct {
	Host      string                `yaml:"host"`
	Endpoints CoreProviderEndpoints `yaml:"endpoints"`
}

type CoreProviderEndpoints struct {
	TokensWithContext providerhelpers.Endpoint `yaml:"tokens_with_context"`
	Tokens            providerhelpers.Endpoint `yaml:"tokens"`
	EncodeLemmas      providerhelpers.Endpoint `yaml:"encode_lemmas"`
	FilterByTopic     providerhelpers.Endpoint `yaml:"filter_by_topic"`
}
