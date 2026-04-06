package config

import (
	"os"
)

type Config struct {
	S3Endpoint  string
	S3AccessKey string
	S3SecretKey string
	S3UseSSL    bool
	S3Bucket    string
	ServerPort  string
	LogLevel    string
	LogDevMode  bool
}

func Load() *Config {
	return &Config{
		S3Endpoint:  getEnv("S3_ENDPOINT", "localhost:9000"),
		S3AccessKey: getEnv("S3_ACCESS_KEY", "minioadmin"),
		S3SecretKey: getEnv("S3_SECRET_KEY", "minioadmin"),
		S3UseSSL:    getEnv("S3_USE_SSL", "false") == "true",
		S3Bucket:    getEnv("S3_BUCKET", "myimages"),
		ServerPort:  getEnv("SERVER_PORT", "8080"),
		LogLevel:    getEnv("LOG_LEVEL", "debug"),
		LogDevMode:  getEnv("LOG_DEV_MODE", "true") == "true",
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
