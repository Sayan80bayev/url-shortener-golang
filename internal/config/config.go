package config

import "os"

type Config struct {
	DBHost        string
	DBPort        int
	DBUser        string
	DBPassword    string
	DBName        string
	RabbitURL     string
	RabbitQueue   string
	AdServiceHost string
}

func LoadConfig() *Config {
	return &Config{
		DBHost:        getEnv("DB_HOST", "localhost"),
		DBPort:        5432,
		DBUser:        getEnv("DB_USER", "postgres"),
		DBPassword:    getEnv("DB_PASSWORD", "user"),
		DBName:        getEnv("DB_NAME", "password"),
		RabbitURL:     getEnv("RABBIT_URL", "amqp://guest:guest@localhost:5672/"),
		RabbitQueue:   getEnv("RABBIT_QUEUE", "links"),
		AdServiceHost: getEnv("AD_SERVICE_HOST", "http://advertisement-service-host"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
