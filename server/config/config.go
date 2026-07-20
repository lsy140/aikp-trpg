package config

import "os"

type Config struct {
	DBDSN      string
	JWTSecret  string
	JWTExpire  int // 小时
	ServerPort string
}

func Load() *Config {
	return &Config{
		DBDSN:      getEnv("DB_DSN", "trpg:trpg@tcp(127.0.0.1:3306)/trpg_backend?charset=utf8mb4&parseTime=True&loc=Local"),
		JWTSecret:  getEnv("JWT_SECRET", "change-me"),
		JWTExpire:  72,
		ServerPort: getEnv("SERVER_PORT", "8080"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
