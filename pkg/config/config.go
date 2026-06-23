// Package config is the shared configuration kernel. It loads a typed, nested
// struct from .env (local) + process env via Viper, binding every nested key so
// AutomaticEnv can resolve it. Each service composes its own Config from these
// building blocks (Postgres, Log) and calls Load.
package config

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"

	"github.com/aziemp66/saldo-learning-hub/pkg/logger"
)

// Postgres is the reusable DB section shared by every DB-backed service.
type Postgres struct {
	// URL, when set, wins over the composed fields below.
	URL      string `mapstructure:"URL"`
	Host     string `mapstructure:"HOST"`
	Port     string `mapstructure:"PORT"`
	Name     string `mapstructure:"NAME"`
	User     string `mapstructure:"USER"`
	Password string `mapstructure:"PASSWORD"` // SECRET
	SSLMode  string `mapstructure:"SSLMODE"`
}

// DSN resolves the Postgres connection string: an explicit URL wins, otherwise
// it is composed from the discrete fields.
func (p Postgres) DSN() string {
	if p.URL != "" {
		return p.URL
	}
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		p.User, p.Password, p.Host, p.Port, p.Name, p.SSLMode)
}

// Log re-exports the logger config so service configs embed a single type.
type Log = logger.Config

// Load populates out (a pointer to a struct with mapstructure tags) from .env +
// process env. setDefaults may register viper defaults before binding; pass nil
// for none. Env var names are the dotted mapstructure path upper-snake-joined,
// e.g. DATABASE.POSTGRES.PASSWORD <- DATABASE_POSTGRES_PASSWORD.
func Load(out any, setDefaults func(v *viper.Viper)) error {
	_ = godotenv.Load() // local convenience; a silent no-op when no .env exists

	v := viper.New()
	if setDefaults != nil {
		setDefaults(v)
	}
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	bindEnvs(v, reflect.ValueOf(out).Elem().Interface())

	if err := v.Unmarshal(out); err != nil {
		return fmt.Errorf("unmarshal config: %w", err)
	}
	return nil
}

// bindEnvs walks the struct's mapstructure tags and binds each leaf key so that
// AutomaticEnv can see keys that have no value in a config file.
func bindEnvs(v *viper.Viper, iface any, parts ...string) {
	ift := reflect.TypeOf(iface)
	ifv := reflect.ValueOf(iface)
	for i := 0; i < ift.NumField(); i++ {
		f := ift.Field(i)
		tag := f.Tag.Get("mapstructure")
		if tag == "" || tag == "-" {
			tag = f.Name
		}
		if ifv.Field(i).Kind() == reflect.Struct {
			bindEnvs(v, ifv.Field(i).Interface(), append(parts, tag)...)
			continue
		}
		_ = v.BindEnv(strings.Join(append(parts, tag), "."))
	}
}
