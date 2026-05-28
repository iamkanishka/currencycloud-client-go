package auth

import (
	"context"
	"fmt"
	"net/url"
	"sync"
	"time"

	"github.com/iamkanishka/currencycloud-client-go/infrastructure/config"
	httpinfra "github.com/iamkanishka/currencycloud-client-go/infrastructure/http"
)

const tokenTTL = 28 * time.Minute

// Session manages the Currencycloud auth token lifecycle.
// It is safe for concurrent use by multiple goroutines.
type Session struct {
	cfg       *config.Config
	transport *httpinfra.Transport
	mu        sync.RWMutex
	token     string
	expiresAt time.Time
}

// New creates a Session. It does not authenticate immediately.
func New(cfg *config.Config, t *httpinfra.Transport) *Session {
	return &Session{cfg: cfg, transport: t}
}

// Token returns the current auth token, refreshing it if necessary.
func (s *Session) Token(ctx context.Context) (string, error) {
	s.mu.RLock()
	if s.token != "" && time.Now().Before(s.expiresAt.Add(-s.cfg.TokenRefreshBuffer)) {
		tok := s.token
		s.mu.RUnlock()
		return tok, nil
	}
	s.mu.RUnlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.token != "" && time.Now().Before(s.expiresAt.Add(-s.cfg.TokenRefreshBuffer)) {
		return s.token, nil
	}
	return s.authenticate(ctx)
}

// Invalidate clears the cached token, forcing re-authentication on the next call.
func (s *Session) Invalidate() {
	s.mu.Lock()
	s.token = ""
	s.expiresAt = time.Time{}
	s.mu.Unlock()
}

// Logout invalidates the token locally and closes the server-side session.
func (s *Session) Logout(ctx context.Context) error {
	s.mu.Lock()
	tok := s.token
	s.token = ""
	s.expiresAt = time.Time{}
	s.mu.Unlock()
	if tok == "" {
		return nil
	}
	// Best-effort — logout errors are intentionally ignored.
	if err := s.transport.Post(ctx, "/v2/authenticate/close_session", tok, url.Values{}, nil); err != nil {
		_ = err //nolint:errcheck
	}
	return nil
}

func (s *Session) authenticate(ctx context.Context) (string, error) {
	params := url.Values{"login_id": {s.cfg.LoginID}, "api_key": {s.cfg.APIKey}}
	var result struct {
		AuthToken string `json:"auth_token"`
	}
	if err := s.transport.PostUnauthenticated(ctx, "/v2/authenticate/api", params, &result); err != nil {
		return "", fmt.Errorf("auth: authentication failed: %w", err)
	}
	if result.AuthToken == "" {
		return "", fmt.Errorf("auth: server returned empty token")
	}
	s.token = result.AuthToken
	s.expiresAt = time.Now().Add(tokenTTL)
	return s.token, nil
}
