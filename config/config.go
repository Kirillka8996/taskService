package config

import (
	"log"

	"github.com/ilyakaznacheev/cleanenv"
)

type ConfigDatabase struct {
	Port     string `env:"PG_PORT" env-default:"5433"`
	Host     string `env:"PG_HOST" env-default:"localhost"`
	Name     string `env:"PG_DATABASE_NAME" env-default:"postgres"`
	User     string `env:"PG_USER" env-default:"postgres"`
	Password string `env:"PG_PASSWORD" env-default:"postgres"`
	SSL      string `env:"SSL_MODE" env-default:"disable"`
}

type Config struct {
	ConfigDB *ConfigDatabase
	AddrAPI  string `env:"ADDR_API" env-default:":8080"`
}

func MustNewConfig() *Config {
	cfg, err := NewConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}
	return cfg
}

func NewConfig() (*Config, error) {
	var cfg Config
	err := cleanenv.ReadConfig(".env", &cfg)
	if err != nil {
		return nil, err
	}

	cfg.ConfigDB = &ConfigDatabase{}
	err = cleanenv.ReadConfig(".env", cfg.ConfigDB)

	if err != nil {
		return nil, err
	}

	return &cfg, nil
}
