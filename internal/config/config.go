package config

import "os"

type Config struct {
	Port    string
	Env     string
	Version string
}

func Load() Config {
	return Config{
		Port:    getEnv("PORT", "8080"),
		Env:     getEnv("ENV", "dev"),
		Version: getEnv("VERSION", "v0.0.1"),
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
