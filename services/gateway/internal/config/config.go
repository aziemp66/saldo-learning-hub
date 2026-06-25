// Package config loads the Gateway (BFF) configuration: the HTTP edge address
// and the upstream gRPC service addresses it fans out to.
package config

import (
	"github.com/spf13/viper"

	"github.com/aziemp66/saldo-learning-hub/pkg/config"
)

// Config is the Gateway's typed, nested configuration. The gateway holds NO DB.
type Config struct {
	App struct {
		Env      string `mapstructure:"ENV"`
		HTTPAddr string `mapstructure:"HTTP_ADDR"`
	} `mapstructure:"APP"`
	Upstreams struct {
		IdentityAddr   string `mapstructure:"IDENTITY_ADDR"`
		AccountingAddr string `mapstructure:"ACCOUNTING_ADDR"`
		ExchangeAddr   string `mapstructure:"EXCHANGE_ADDR"`
	} `mapstructure:"UPSTREAMS"`
	Log config.Log `mapstructure:"LOG"`
}

// Load builds the config with sane defaults for local development.
func Load() (Config, error) {
	var cfg Config
	err := config.Load(&cfg, func(v *viper.Viper) {
		v.SetDefault("APP.ENV", "development")
		v.SetDefault("APP.HTTP_ADDR", ":6900")
		v.SetDefault("UPSTREAMS.IDENTITY_ADDR", "localhost:6901")
		v.SetDefault("UPSTREAMS.ACCOUNTING_ADDR", "localhost:6902")
		v.SetDefault("UPSTREAMS.EXCHANGE_ADDR", "localhost:6903")
		v.SetDefault("LOG.LEVEL", "info")
		v.SetDefault("LOG.FORMAT", "json")
	})
	return cfg, err
}
