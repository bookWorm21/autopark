package config

import (
	"time"

	"autopark/pkg/env"
	"autopark/pkg/logger"

	"github.com/ilyakaznacheev/cleanenv"
)

const (
	// DefaultConfigPath -
	DefaultConfigPath = "config/local.yaml"

	// AppName -
	AppName = "autopark"
)

// Config -
type Config struct {
	AppPort int        `yaml:"app_port"`
	Env     env.Env    `yaml:"env"`
	Log     Log        `yaml:"log"`
	DB      DBConfig   `yaml:"db"`
	Auth    AuthConfig `yaml:"auth"`
}

// Log -
type Log struct {
	Level logger.LogLevel `yaml:"level" env-default:"info"`
}

// DBConfig -
type DBConfig struct {
	Host     string `yaml:"host" env:"POSTGRES_HOST" env-required:"true"`
	Port     int    `yaml:"port" env:"POSTGRES_PORT" env-default:"5432"`
	Name     string `yaml:"name" env:"POSTGRES_NAME" env-required:"true"`
	User     string `yaml:"user" env:"POSTGRES_USER" env-required:"true"`
	Password string `yaml:"-" env:"POSTGRES_PASS" env-required:"true"`
	SSLMode  string `yaml:"ssl_mode" env:"DB_SSL_MODE" env-default:"disable"`

	MaxConns        int32         `yaml:"max_conns" env:"DB_MAX_CONNS" env-default:"10"`
	MinConns        int32         `yaml:"min_conns" env:"DB_MIN_CONNS" env-default:"1"`
	MaxConnIdleTime time.Duration `yaml:"max_conn_idle_time" env:"DB_MAX_CONN_IDLE_TIME" env-default:"15m"`
	MaxConnLifetime time.Duration `yaml:"max_conn_lifetime" env:"DB_MAX_CONN_LIFETIME" env-default:"1h"`
	HealthCheckTime time.Duration `yaml:"health_check_time" env:"DB_HEALTH_CHECK_TIME" env-default:"1m"`
}

// AuthConfig -
type AuthConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Realm    string `yaml:"realm"`
	ClientID string `yaml:"client_id"`
}

// LoadConfig -
func LoadConfig(configPath string) (Config, error) {
	var config Config
	err := cleanenv.ReadConfig(configPath, &config)
	if err != nil {
		return Config{}, err
	}
	return config, nil
}
