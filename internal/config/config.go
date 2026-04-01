package config

import "os"

type Config struct {
    Port             string
    BrasilAPIBaseURL string
}

func Load() Config {
    port := getEnv("PORT", "8080")
    baseURL := getEnv("BRASIL_API_BASE_URL", "https://brasilapi.com.br/api")

    return Config{
        Port:             port,
        BrasilAPIBaseURL: baseURL,
    }
}

func getEnv(key, fallback string) string {
    value := os.Getenv(key)
    if value == "" {
        return fallback
    }

    return value
}
