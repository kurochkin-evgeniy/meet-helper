package config

import (
	"testing"
	"time"
)

func TestLoad_Defaults(t *testing.T) {
	cfg := Load()
	if cfg.SpeechProvider != "mock" {
		t.Errorf("SpeechProvider: got %q, want mock", cfg.SpeechProvider)
	}
	if cfg.WorkerConcurrency != 3 {
		t.Errorf("WorkerConcurrency: got %d, want 3", cfg.WorkerConcurrency)
	}
	if cfg.SpeechTimeout != 10*time.Minute {
		t.Errorf("SpeechTimeout: got %v, want 10m", cfg.SpeechTimeout)
	}
	if cfg.MaxUploadSize != 50<<20 {
		t.Errorf("MaxUploadSize: got %d, want %d", cfg.MaxUploadSize, 50<<20)
	}
}

func TestLoad_EnvOverridesDefault(t *testing.T) {
	t.Setenv("MEET_SPEECH_PROVIDER", "speechmatics")
	t.Setenv("MEET_WORKER_CONCURRENCY", "7")
	t.Setenv("MEET_SPEECH_TIMEOUT", "2m")
	t.Setenv("MEET_MAX_UPLOAD_SIZE", "1024")
	t.Setenv("MEET_SERVER_URL", "http://example.test")

	cfg := Load()
	if cfg.SpeechProvider != "speechmatics" {
		t.Errorf("SpeechProvider: got %q, want speechmatics", cfg.SpeechProvider)
	}
	if cfg.WorkerConcurrency != 7 {
		t.Errorf("WorkerConcurrency: got %d, want 7", cfg.WorkerConcurrency)
	}
	if cfg.SpeechTimeout != 2*time.Minute {
		t.Errorf("SpeechTimeout: got %v, want 2m", cfg.SpeechTimeout)
	}
	if cfg.MaxUploadSize != 1024 {
		t.Errorf("MaxUploadSize: got %d, want 1024", cfg.MaxUploadSize)
	}
	if cfg.ServerURL != "http://example.test" {
		t.Errorf("ServerURL: got %q, want http://example.test", cfg.ServerURL)
	}
}

func TestLoad_InvalidEnvFallsBackToDefault(t *testing.T) {
	t.Setenv("MEET_WORKER_CONCURRENCY", "not-an-int")
	t.Setenv("MEET_SPEECH_TIMEOUT", "bogus")
	t.Setenv("MEET_MAX_UPLOAD_SIZE", "nope")

	cfg := Load()
	if cfg.WorkerConcurrency != 3 {
		t.Errorf("WorkerConcurrency: got %d, want 3", cfg.WorkerConcurrency)
	}
	if cfg.SpeechTimeout != 10*time.Minute {
		t.Errorf("SpeechTimeout: got %v, want 10m", cfg.SpeechTimeout)
	}
	if cfg.MaxUploadSize != 50<<20 {
		t.Errorf("MaxUploadSize: got %d, want %d", cfg.MaxUploadSize, 50<<20)
	}
}

func TestLoad_OptionOverridesEnv(t *testing.T) {
	t.Setenv("MEET_SERVER_URL", "http://from-env")
	t.Setenv("MEET_CLI_TIMEOUT", "10s")
	t.Setenv("MEET_WORKER_CONCURRENCY", "9")

	cfg := Load(
		WithServerURL("http://from-opt"),
		WithCLITimeout(5*time.Second),
		WithWorkerConcurrency(1),
	)
	if cfg.ServerURL != "http://from-opt" {
		t.Errorf("ServerURL: got %q, want http://from-opt", cfg.ServerURL)
	}
	if cfg.CLITimeout != 5*time.Second {
		t.Errorf("CLITimeout: got %v, want 5s", cfg.CLITimeout)
	}
	if cfg.WorkerConcurrency != 1 {
		t.Errorf("WorkerConcurrency: got %d, want 1", cfg.WorkerConcurrency)
	}
}

func TestLoad_GenericWith(t *testing.T) {
	cfg := Load(
		With(func(c *Config, v string) { c.APIKey = v }, "secret"),
		With(func(c *Config, v string) { c.ServerAddr = v }, ":9090"),
	)
	if cfg.APIKey != "secret" {
		t.Errorf("APIKey: got %q, want secret", cfg.APIKey)
	}
	if cfg.ServerAddr != ":9090" {
		t.Errorf("ServerAddr: got %q, want :9090", cfg.ServerAddr)
	}
}

func TestMustLoad_DelegatesToLoad(t *testing.T) {
	t.Setenv("MEET_LLM_PROVIDER", "deepseek")
	if MustLoad().LLMProvider != "deepseek" {
		t.Errorf("MustLoad LLMProvider: got %q, want deepseek", MustLoad().LLMProvider)
	}
}
