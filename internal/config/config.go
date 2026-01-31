package config

import (
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	ServerPort      int           `mapstructure:"server_port"`
	BatchSize       int           `mapstructure:"batch_size"`
	BatchTimeout    time.Duration `mapstructure:"batch_timeout"`
	WorkerCount     int           `mapstructure:"worker_count"`
	InputBufferSize int           `mapstructure:"input_buffer_size"`
}

func Load() (*Config, error) {
	v := viper.New()
	v.SetEnvPrefix("INGESTOR")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Defaults
	v.SetDefault("server_port", 8080)
	v.SetDefault("batch_size", 100)
	v.SetDefault("batch_timeout", 500*time.Millisecond)
	v.SetDefault("worker_count", 10)
	v.SetDefault("input_buffer_size", 1000)

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
