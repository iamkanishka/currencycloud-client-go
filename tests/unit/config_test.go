package unit_test

import (
	"strings"
	"testing"
	"time"

	"github.com/iamkanishka/currencycloud-client-go/infrastructure/config"
)

func TestConfig_ValidDefaults(t *testing.T) {
	cfg, err := config.New("user@example.com", "api-key")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Environment != config.Demo {
		t.Errorf("expected Demo, got %s", cfg.Environment)
	}
	if cfg.BaseURL != "https://devapi.currencycloud.com" {
		t.Errorf("unexpected BaseURL: %s", cfg.BaseURL)
	}
	if cfg.MaxRetries != 5 {
		t.Errorf("expected MaxRetries=5, got %d", cfg.MaxRetries)
	}
}
func TestConfig_Production(t *testing.T) {
	cfg, err := config.New("u@e.com", "k", config.WithEnvironment(config.Production))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BaseURL != "https://api.currencycloud.com" {
		t.Errorf("unexpected BaseURL: %s", cfg.BaseURL)
	}
}
func TestConfig_MissingLoginID(t *testing.T) {
	_, err := config.New("", "api-key")
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "LoginID") {
		t.Errorf("expected LoginID in error: %v", err)
	}
}
func TestConfig_MissingAPIKey(t *testing.T) {
	_, err := config.New("user@example.com", "")
	if err == nil {
		t.Fatal("expected error")
	}
}
func TestConfig_InvalidRetry(t *testing.T) {
	_, err := config.New("u@e.com", "k", config.WithRetryBaseDelay(10*time.Second), config.WithRetryMaxDelay(1*time.Second))
	if err == nil {
		t.Fatal("expected error when RetryMaxDelay < RetryBaseDelay")
	}
}
func TestConfig_WithOptions(t *testing.T) {
	cfg, err := config.New("u@e.com", "k",
		config.WithTimeout(10*time.Second), config.WithMaxRetries(3),
		config.WithUserAgent("myapp/1.0"), config.WithMaxIdleConns(50),
	)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Timeout != 10*time.Second {
		t.Errorf("expected 10s, got %v", cfg.Timeout)
	}
	if cfg.MaxRetries != 3 {
		t.Errorf("expected 3, got %d", cfg.MaxRetries)
	}
	if cfg.UserAgent != "myapp/1.0" {
		t.Errorf("expected myapp/1.0, got %s", cfg.UserAgent)
	}
}
func TestConfig_Must_Panics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic")
		}
	}()
	config.Must("", "")
}
func TestConfig_WithBaseURL(t *testing.T) {
	cfg, err := config.New("u@e.com", "k", config.WithBaseURL("http://localhost:9999"))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.BaseURL != "http://localhost:9999" {
		t.Errorf("expected override URL, got %s", cfg.BaseURL)
	}
}
