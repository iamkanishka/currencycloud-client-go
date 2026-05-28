// Package config provides validated configuration for the Currencycloud client.
package config

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Environment selects the Currencycloud API environment.
type Environment string

// Available environments.
const (
	// Demo points at the sandbox (devapi.currencycloud.com).
	Demo Environment = "demo"
	// Production points at the live API (api.currencycloud.com).
	Production Environment = "production"
)

var baseURLs = map[Environment]string{
	Demo:       "https://devapi.currencycloud.com",
	Production: "https://api.currencycloud.com",
}

// Config holds all runtime configuration for the Currencycloud client.
type Config struct {
	Environment         Environment
	LoginID             string
	APIKey              string
	BaseURL             string
	Timeout             time.Duration
	ConnectTimeout      time.Duration
	MaxRetries          int
	RetryBaseDelay      time.Duration
	RetryMaxDelay       time.Duration
	TokenRefreshBuffer  time.Duration
	UserAgent           string
	MaxIdleConns        int
	MaxIdleConnsPerHost int
}

// Option is a functional option for Config.
type Option func(*Config)

// WithEnvironment sets the API environment.
func WithEnvironment(env Environment) Option {
	return func(c *Config) { c.Environment = env }
}

// WithTimeout sets the HTTP request timeout.
func WithTimeout(d time.Duration) Option { return func(c *Config) { c.Timeout = d } }

// WithConnectTimeout sets the TCP dial timeout.
func WithConnectTimeout(d time.Duration) Option { return func(c *Config) { c.ConnectTimeout = d } }

// WithMaxRetries sets the maximum retry attempts on transient errors.
func WithMaxRetries(n int) Option { return func(c *Config) { c.MaxRetries = n } }

// WithRetryBaseDelay sets the initial exponential backoff delay.
func WithRetryBaseDelay(d time.Duration) Option { return func(c *Config) { c.RetryBaseDelay = d } }

// WithRetryMaxDelay caps the exponential backoff delay.
func WithRetryMaxDelay(d time.Duration) Option { return func(c *Config) { c.RetryMaxDelay = d } }

// WithTokenRefreshBuffer sets how early to proactively refresh the auth token.
func WithTokenRefreshBuffer(d time.Duration) Option {
	return func(c *Config) { c.TokenRefreshBuffer = d }
}

// WithUserAgent overrides the HTTP User-Agent header.
func WithUserAgent(ua string) Option { return func(c *Config) { c.UserAgent = ua } }

// WithMaxIdleConns sets the HTTP transport connection pool size.
func WithMaxIdleConns(n int) Option { return func(c *Config) { c.MaxIdleConns = n } }

// WithBaseURL overrides the resolved base URL (for local/mock server testing).
func WithBaseURL(url string) Option { return func(c *Config) { c.BaseURL = url } }

// New creates and validates a Config with sensible defaults.
func New(loginID, apiKey string, opts ...Option) (*Config, error) {
	c := &Config{
		Environment: Demo, LoginID: loginID, APIKey: apiKey,
		Timeout: 30 * time.Second, ConnectTimeout: 5 * time.Second,
		MaxRetries: 5, RetryBaseDelay: 500 * time.Millisecond, RetryMaxDelay: 30 * time.Second,
		TokenRefreshBuffer: 2 * time.Minute, UserAgent: "currencycloud-client-go/1.0.0",
		MaxIdleConns: 100, MaxIdleConnsPerHost: 10,
	}
	for _, opt := range opts {
		opt(c)
	}
	if err := c.validate(); err != nil {
		return nil, err
	}
	if c.BaseURL == "" {
		url, ok := baseURLs[c.Environment]
		if !ok {
			return nil, fmt.Errorf("config: unknown environment %q", c.Environment)
		}
		c.BaseURL = url
	}
	return c, nil
}

// Must is like New but panics on invalid configuration.
func Must(loginID, apiKey string, opts ...Option) *Config {
	c, err := New(loginID, apiKey, opts...)
	if err != nil {
		panic(err)
	}
	return c
}

func (c *Config) validate() error {
	var errs []string
	if c.LoginID == "" {
		errs = append(errs, "LoginID is required")
	}
	if c.APIKey == "" {
		errs = append(errs, "APIKey is required")
	}
	if c.Timeout <= 0 {
		errs = append(errs, "Timeout must be positive")
	}
	if c.MaxRetries < 0 {
		errs = append(errs, "MaxRetries must be non-negative")
	}
	if c.RetryBaseDelay <= 0 {
		errs = append(errs, "RetryBaseDelay must be positive")
	}
	if c.RetryMaxDelay < c.RetryBaseDelay {
		errs = append(errs, "RetryMaxDelay must be >= RetryBaseDelay")
	}
	if len(errs) > 0 {
		return errors.New("config: " + strings.Join(errs, "; "))
	}
	return nil
}
