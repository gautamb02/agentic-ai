package config

type Config struct {
	AppName string
	Version string
	Port    int
}

func NewConfig() *Config {
	return &Config{
		AppName: "AgenticAI",
		Version: "1.0.0",
		Port:    8080,
	}
}
