package config

import "github.com/spf13/viper"

// Config holds the application configuration.
type Config struct {
	Verbose bool        `yaml:"verbose"`
	Greet   GreetConfig `yaml:"greet"`
}

// GreetConfig holds greeting-related configuration.
type GreetConfig struct {
	Name string `yaml:"name"`
}

// Load reads the viper configuration into a typed Config struct.
func Load() (*Config, error) {
	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
