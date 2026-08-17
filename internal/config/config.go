package config

import (
	"fmt"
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

// Option is a generic functional option.
type Option[T any] func(*T)

func Load(opts ...Option[Config]) *Config {
	c := &Config{
		DatabaseURL:          fromEnv("MEET_DATABASE_URL", "postgres://localhost:5432/meet_helper?sslmode=disable"),
		SpeechProvider:       fromEnv("MEET_SPEECH_PROVIDER", "mock"),
		LLMProvider:          fromEnv("MEET_LLM_PROVIDER", "gigachat"),
		GigaChatClientID:     fromEnv("MEET_GIGACHAT_CLIENT_ID", ""),
		GigaChatClientSecret: fromEnv("MEET_GIGACHAT_CLIENT_SECRET", ""),
		GigaChatScope:        fromEnv("MEET_GIGACHAT_SCOPE", "GIGACHAT_API_PERS"),
		GigaChatAuthURL:      fromEnv("MEET_GIGACHAT_AUTH_URL", "https://ngw.devices.sberbank.ru:9443/api/v2/oauth"),
		GigaChatBaseURL:      fromEnv("MEET_GIGACHAT_BASE_URL", "https://gigachat.devices.sberbank.ru/api/v1"),
		GigaChatModel:        fromEnv("MEET_GIGACHAT_MODEL", "GigaChat-Max"),
		DeepSeekBaseURL:      fromEnv("MEET_DEEPSEEK_BASE_URL", "https://api.deepseek.com"),
		DeepSeekAPIKey:       fromEnv("MEET_DEEPSEEK_API_KEY", ""),
		DeepSeekModel:        fromEnv("MEET_DEEPSEEK_MODEL", "deepseek-chat"),
		SpeechmaticsAPIKey:   fromEnv("MEET_SPEECHMATICS_API_KEY", ""),
		SpeechmaticsBaseURL:  fromEnv("MEET_SPEECHMATICS_BASE_URL", "https://asr.api.speechmatics.com/v2"),
		SpeechmaticsLanguage: fromEnv("MEET_SPEECHMATICS_LANGUAGE", "ru"),
		SpeechmaticsModel:    fromEnv("MEET_SPEECHMATICS_MODEL", "enhanced"),
		WorkerConcurrency:    fromEnv("MEET_WORKER_CONCURRENCY", 3),
		UploadDir:            fromEnv("MEET_UPLOAD_DIR", "./data/uploads"),
		SpeechTimeout:        fromEnv("MEET_SPEECH_TIMEOUT", 10*time.Minute),
		LLMTimeout:           fromEnv("MEET_LLM_TIMEOUT", 120*time.Second),
		ServerAddr:           fromEnv("MEET_SERVER_ADDR", ":8080"),
		MaxUploadSize:        fromEnv("MEET_MAX_UPLOAD_SIZE", int64(50<<20)),
		ServerURL:            fromEnv("MEET_SERVER_URL", "http://localhost:8080"),
		APIKey:               fromEnv("MEET_API_KEY", ""),
		CLITimeout:           fromEnv("MEET_CLI_TIMEOUT", 30*time.Second),
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

func MustLoad() *Config {
	return Load()
}

func With[T any](set func(*Config, T), v T) Option[Config] {
	return func(c *Config) { set(c, v) }
}

func WithServerURL(v string) Option[Config] {
	return func(c *Config) { c.ServerURL = v }
}

func WithCLITimeout(v time.Duration) Option[Config] {
	return func(c *Config) { c.CLITimeout = v }
}

func WithWorkerConcurrency(n int) Option[Config] {
	return func(c *Config) { c.WorkerConcurrency = n }
}

func fromEnv[T any](key string, def T) T {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return def
	}
	parsed, err := parseEnv[T](v)
	if err != nil {
		return def
	}
	return parsed
}

func parseEnv[T any](s string) (T, error) {
	var zero T
	switch p := any(&zero).(type) {
	case *string:
		*p = s
		return zero, nil
	case *int:
		n, err := strconv.Atoi(s)
		if err != nil {
			return zero, err
		}
		*p = n
		return zero, nil
	case *int64:
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return zero, err
		}
		*p = n
		return zero, nil
	case *time.Duration:
		d, err := time.ParseDuration(s)
		if err != nil {
			return zero, err
		}
		*p = d
		return zero, nil
	default:
		return zero, fmt.Errorf("unsupported env type %T", zero)
	}
}
