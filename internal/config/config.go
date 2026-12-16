package config

import (
	"fmt"
	"mainstreet/internal/constants"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/spf13/viper"
)

var cfg Config

type ServerCfg struct {
	RunEnv constants.Env `mapstructure:"run_env" validate:"required,oneof=DEV STG PROD"`
	Port   int           `mapstructure:"port" validate:"required"`
}

type Config struct {
	Server *ServerCfg `mapstructure:"server" validate:"required"`
}

func Load() error {
	v := viper.New()

	v.SetEnvPrefix("MAINSTREET")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	keys := []string{
		"server.run_env",
		"server.port",
	}

	for _, key := range keys {
		if err := v.BindEnv(key); err != nil {
			return fmt.Errorf("failed to bind env %s: %w", key, err)
		}
	}

	if err := v.Unmarshal(&cfg); err != nil {
		return fmt.Errorf("failed to unmarshal config: %w", err)
	}

	if err := validator.New().Struct(&cfg); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}

	return nil
}

func GetServerCfg() *ServerCfg {
	return cfg.Server
}
