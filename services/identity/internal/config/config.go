// Package config loads the Identity service configuration from env/.env.
package config

import (
	"github.com/spf13/viper"

	"github.com/aziemp66/saldo-learning-hub/pkg/config"
)

// Config is the Identity service's typed, nested configuration.
type Config struct {
	App struct {
		Env      string `mapstructure:"ENV"`
		GRPCAddr string `mapstructure:"GRPC_ADDR"`
	} `mapstructure:"APP"`
	Database struct {
		Postgres config.Postgres `mapstructure:"POSTGRES"`
		URL      string          `mapstructure:"URL"` // wins over Postgres.* when set
	} `mapstructure:"DATABASE"`
	Log config.Log `mapstructure:"LOG"`
}

// DSN resolves the Postgres connection string (explicit URL wins).
func (c Config) DSN() string {
	if c.Database.URL != "" {
		return c.Database.URL
	}
	return c.Database.Postgres.DSN()
}

// Load builds the config with sane defaults for local development.
func Load() (Config, error) {
	var cfg Config
	err := config.Load(&cfg, func(v *viper.Viper) {
		v.SetDefault("APP.ENV", "development")
		v.SetDefault("APP.GRPC_ADDR", ":9001")
		v.SetDefault("DATABASE.URL", "postgres://saldo:saldo@localhost:5432/identity_db?sslmode=disable")
		v.SetDefault("DATABASE.POSTGRES.SSLMODE", "disable")
		v.SetDefault("LOG.LEVEL", "info")
		v.SetDefault("LOG.FORMAT", "json")
	})
	return cfg, err
}
