package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	DatabaseURL             string
	SpeechProvider          string
	LLMProvider             string
	GigaChatClientID        string
	GigaChatClientSecret    string
	GigaChatScope           string
	GigaChatAuthURL         string
	GigaChatBaseURL         string
	GigaChatModel           string
	DeepSeekBaseURL         string
	DeepSeekAPIKey          string
	DeepSeekModel           string
	SpeechmaticsAPIKey      string
	SpeechmaticsBaseURL     string
	SpeechmaticsLanguage    string
	SpeechmaticsModel       string
	WorkerConcurrency       int
	UploadDir               string
	SpeechTimeout           time.Duration
	LLMTimeout              time.Duration
	ServerAddr              string
	MaxUploadSize           int64
	ServerURL               string
	APIKey                  string
	CLITimeout              time.Duration
}

func MustLoad() *Config {
	return &Config{
		DatabaseURL:          getEnv("MEET_DATABASE_URL", "postgres://localhost:5432/meet_helper?sslmode=disable"),
		SpeechProvider:       getEnv("MEET_SPEECH_PROVIDER", "mock"),
		LLMProvider:          getEnv("MEET_LLM_PROVIDER", "gigachat"),
		GigaChatClientID:     getEnv("MEET_GIGACHAT_CLIENT_ID", ""),
		GigaChatClientSecret: getEnv("MEET_GIGACHAT_CLIENT_SECRET", ""),
		GigaChatScope:        getEnv("MEET_GIGACHAT_SCOPE", "GIGACHAT_API_PERS"),
		GigaChatAuthURL:      getEnv("MEET_GIGACHAT_AUTH_URL", "https://ngw.devices.sberbank.ru:9443/api/v2/oauth"),
		GigaChatBaseURL:      getEnv("MEET_GIGACHAT_BASE_URL", "https://gigachat.devices.sberbank.ru/api/v1"),
		GigaChatModel:        getEnv("MEET_GIGACHAT_MODEL", "GigaChat-Max"),
		DeepSeekBaseURL:      getEnv("MEET_DEEPSEEK_BASE_URL", "https://api.deepseek.com"),
		DeepSeekAPIKey:       getEnv("MEET_DEEPSEEK_API_KEY", ""),
		DeepSeekModel:        getEnv("MEET_DEEPSEEK_MODEL", "deepseek-chat"),
		SpeechmaticsAPIKey:   getEnv("MEET_SPEECHMATICS_API_KEY", ""),
		SpeechmaticsBaseURL:  getEnv("MEET_SPEECHMATICS_BASE_URL", "https://asr.api.speechmatics.com/v2"),
		SpeechmaticsLanguage: getEnv("MEET_SPEECHMATICS_LANGUAGE", "ru"),
		SpeechmaticsModel:    getEnv("MEET_SPEECHMATICS_MODEL", "enhanced"),
		WorkerConcurrency:    getEnvInt("MEET_WORKER_CONCURRENCY", 3),
		UploadDir:            getEnv("MEET_UPLOAD_DIR", "./data/uploads"),
		SpeechTimeout:        getEnvDuration("MEET_SPEECH_TIMEOUT", 10*time.Minute),
		LLMTimeout:           getEnvDuration("MEET_LLM_TIMEOUT", 120*time.Second),
		ServerAddr:           getEnv("MEET_SERVER_ADDR", ":8080"),
		MaxUploadSize:        getEnvInt64("MEET_MAX_UPLOAD_SIZE", 50<<20),
		ServerURL:            getEnv("MEET_SERVER_URL", "http://localhost:8080"),
		APIKey:               getEnv("MEET_API_KEY", ""),
		CLITimeout:           getEnvDuration("MEET_CLI_TIMEOUT", 30*time.Second),
	}
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return defaultVal
}

func getEnvInt64(key string, defaultVal int64) int64 {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	}
	return defaultVal
}

func getEnvDuration(key string, defaultVal time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return defaultVal
}
