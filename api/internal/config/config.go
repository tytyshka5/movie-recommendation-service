package config

import (
	"errors"
	"fmt"
	"os"
)

type Config struct {
	DB    DBConfig
	Redis RedisConfig
	API   APIConfig
	ML    MLConfig
}

type DBConfig struct {
	Host     string
	Port     string
	Name     string
	User     string
	Password string
}

type RedisConfig struct {
	Host string
	Port string
}

type APIConfig struct {
	Port string
}

type MLConfig struct {
	ServiceURL string
}

func Load() (Config, error) {
	cfg := Config{
		DB: DBConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			Name:     getEnv("DB_NAME", "recommendation_db"),
			User:     getEnv("DB_USER", "admin"),
			Password: getEnv("DB_PASSWORD", "admin"),
		},
		Redis: RedisConfig{
			Host: getEnv("REDIS_HOST", "localhost"),
			Port: getEnv("REDIS_PORT", "6379"),
		},
		API: APIConfig{
			Port: getEnv("API_PORT", "8080"),
		},
		ML: MLConfig{
			ServiceURL: getEnv("ML_SERVICE_URL", "http://localhost:8000"),
		},
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c Config) Validate() error {
	required := map[string]string{
		"DB_HOST":        c.DB.Host,
		"DB_PORT":        c.DB.Port,
		"DB_NAME":        c.DB.Name,
		"DB_USER":        c.DB.User,
		"DB_PASSWORD":    c.DB.Password,
		"REDIS_HOST":     c.Redis.Host,
		"REDIS_PORT":     c.Redis.Port,
		"API_PORT":       c.API.Port,
		"ML_SERVICE_URL": c.ML.ServiceURL,
	}

	for key, value := range required {
		if value == "" {
			return fmt.Errorf("%s is required", key)
		}
	}

	return nil
}

func (c DBConfig) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		c.User,
		c.Password,
		c.Host,
		c.Port,
		c.Name,
	)
}

func (c RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%s", c.Host, c.Port)
}

func getEnv(key string, fallback string) string {
	value, exists := os.LookupEnv(key)
	if !exists {
		return fallback
	}

	return value
}

var ErrInvalidConfig = errors.New("invalid config")
