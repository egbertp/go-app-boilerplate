// Package config loads and validates application configuration from the
// environment. All keys are prefixed with GO_APP_BOILERPLATE_ and use a dot
// as the path separator, e.g. GO_APP_BOILERPLATE_SERVER.PORT.
package config

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/v2"
)

const envPrefix = "GO_APP_BOILERPLATE_"

type Config struct {
	Env    string       `koanf:"env"    validate:"required,oneof=local development staging production"`
	Server ServerConfig `koanf:"server" validate:"required"`
	Log    LogConfig    `koanf:"log"`
}

type ServerConfig struct {
	Port               string   `koanf:"port"                 validate:"required"`
	ReadTimeout        int      `koanf:"read_timeout"         validate:"required"` // seconds
	WriteTimeout       int      `koanf:"write_timeout"        validate:"required"` // seconds
	IdleTimeout        int      `koanf:"idle_timeout"         validate:"required"` // seconds
	CORSAllowedOrigins []string `koanf:"cors_allowed_origins"`
}

type LogConfig struct {
	Level  string `koanf:"level"  validate:"omitempty,oneof=debug info warn error"`
	Format string `koanf:"format" validate:"omitempty,oneof=json console"`
}

// defaults returns a Config pre-populated with sensible defaults. Values
// present in the environment are merged on top of these during Load.
func defaults() *Config {
	return &Config{
		Env: "local",
		Server: ServerConfig{
			Port:         "8080",
			ReadTimeout:  30,
			WriteTimeout: 30,
			IdleTimeout:  60,
		},
		Log: LogConfig{
			Level:  "info",
			Format: "console",
		},
	}
}

// Load reads configuration from the environment, applies defaults for any
// unset values, and validates the result.
func Load() (*Config, error) {
	k := koanf.New(".")

	provider := env.Provider(envPrefix, ".", func(s string) string {
		return strings.ToLower(strings.TrimPrefix(s, envPrefix))
	})
	if err := k.Load(provider, nil); err != nil {
		return nil, fmt.Errorf("load env: %w", err)
	}

	cfg := defaults()
	if err := k.Unmarshal("", cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	if err := validator.New().Struct(cfg); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}

	return cfg, nil
}
