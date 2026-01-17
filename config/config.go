package config

import (
	"github.com/spf13/viper"
)

var cfg *Config

type Config struct {
	AppName           string `mapstructure:"APP_NAME"`
	Version           string `mapstructure:"VERSION"`
	Port              int    `mapstructure:"PORT"`
	HuggingFaceToken  string `mapstructure:"HUGGINGFACE_TOKEN"`
	HuggingFaceModel  string `mapstructure:"HUGGINGFACE_MODEL"`
}

func GetConfig() *Config {
	if cfg == nil {
		cfg = readConfig()
	}
	return cfg
}

func readConfig() *Config {
	viper.SetConfigFile(".env")
	viper.SetConfigType("env")

	// Set defaults
	viper.SetDefault("APP_NAME", "AgenticAI")
	viper.SetDefault("VERSION", "1.0.0")
	viper.SetDefault("PORT", 8080)
	viper.SetDefault("HUGGINGFACE_MODEL", "mistralai/Mistral-7B-Instruct-v0.1")

	// Read from environment variables
	viper.AutomaticEnv()

	// Read config file (ignore error if .env doesn't exist)
	viper.ReadInConfig()

	var config Config
	viper.Unmarshal(&config)

	return &config
}
