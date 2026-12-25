package config

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	TotalLimit    int
	TimeLimit     int
	FinalComment  string
	StreamURL     string
	YouTubeAPIKey string
	RedisHost     string
	RedisPort     string
	RedisPassword string
	RedisDB       int
	RedisCount    int
}

// LoadConfig reads filePath into the environment and builds a validated Config.
func LoadConfig(filePath string) (*Config, error) {
	if err := loadEnvFile(filePath); err != nil {
		return nil, fmt.Errorf("error loading .env file: %w", err)
	}

	config := &Config{
		FinalComment:  os.Getenv("FINAL_COMMENT"),
		StreamURL:     os.Getenv("STREAM_URL"),
		YouTubeAPIKey: os.Getenv("YOUTUBE_API_KEY"),
		RedisHost:     cmp.Or(os.Getenv("REDIS_HOST"), "localhost"),
		RedisPort:     cmp.Or(os.Getenv("REDIS_PORT"), "6379"),
		RedisPassword: os.Getenv("REDIS_PASSWORD"),
	}
	if config.FinalComment == "" {
		return nil, errors.New("FINAL_COMMENT must be set: only its characters are counted")
	}

	for _, n := range []struct {
		key           string
		dst           *int
		fallback, min int
	}{
		{"TOTAL_LIMIT", &config.TotalLimit, 100, 1},
		{"TIME_LIMIT", &config.TimeLimit, 3600, 1},
		{"REDIS_COUNT", &config.RedisCount, 5, 1},
		{"REDIS_DB", &config.RedisDB, 0, 0},
	} {
		value, err := getEnvAsInt(n.key, n.fallback)
		if err != nil {
			return nil, err
		}
		if value < n.min {
			return nil, fmt.Errorf("%s must be at least %d, got %d", n.key, n.min, value)
		}
		*n.dst = value
	}

	return config, nil
}

// getEnvAsInt returns defaultValue when key is unset and an error when it is not a number.
func getEnvAsInt(key string, defaultValue int) (int, error) {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue, nil
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return 0, fmt.Errorf("%s must be a whole number, got %q", key, valueStr)
	}
	return value, nil
}

func loadEnvFile(filePath string) error {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	for line := range strings.SplitSeq(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		value = strings.Trim(value, "\"")
		value = strings.Trim(value, "'")

		os.Setenv(key, value)
	}

	return nil
}
