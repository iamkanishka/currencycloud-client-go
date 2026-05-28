package http

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/iamkanishka/currencycloud-client-go/domain/shared"
	"github.com/iamkanishka/currencycloud-client-go/infrastructure/config"
)

const (
	contentTypeForm = "application/x-www-form-urlencoded"
	contentTypeJSON = "application/json"
)

// Transport wraps http.Client with Currencycloud-specific request building
// and response parsing.
type Transport struct {
	httpClient *http.Client
	cfg        *config.Config
}

// New constructs a Transport configured from cfg.
func New(cfg *config.Config) *Transport {
	dialer := &net.Dialer{Timeout: cfg.ConnectTimeout, KeepAlive: 30 * time.Second}
	return &Transport{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout: cfg.Timeout,
			Transport: &http.Transport{
				DialContext:           dialer.DialContext,
				MaxIdleConns:          cfg.MaxIdleConns,
				MaxIdleConnsPerHost:   cfg.MaxIdleConnsPerHost,
				IdleConnTimeout:       90 * time.Second,
				TLSHandshakeTimeout:   10 * time.Second,
				ExpectContinueTimeout: 1 * time.Second,
				ForceAttemptHTTP2:     true,
			},
		},
	}
}

// Get performs an authenticated GET request.
func (t *Transport) Get(ctx context.Context, path, token string, params url.Values, out interface{}) error {
	fullURL := t.cfg.BaseURL + path
	if len(params) > 0 {
		fullURL += "?" + params.Encode()
	}
	return t.do(ctx, http.MethodGet, fullURL, token, nil, out)
}

// Post performs an authenticated form-encoded POST request.
func (t *Transport) Post(ctx context.Context, path, token string, params url.Values, out interface{}) error {
	return t.doForm(ctx, http.MethodPost, path, token, params, out)
}

// PostUnauthenticated performs an unauthenticated form POST (login endpoint).
func (t *Transport) PostUnauthenticated(ctx context.Context, path string, params url.Values, out interface{}) error {
	return t.doForm(ctx, http.MethodPost, path, "", params, out)
}

// Delete performs an authenticated DELETE request.
func (t *Transport) Delete(ctx context.Context, path, token string, params url.Values, out interface{}) error {
	return t.doForm(ctx, http.MethodDelete, path, token, params, out)
}

// Put performs an authenticated PUT request.
func (t *Transport) Put(ctx context.Context, path, token string, params url.Values, out interface{}) error {
	return t.doForm(ctx, http.MethodPut, path, token, params, out)
}

func (t *Transport) doForm(ctx context.Context, method, path, token string, params url.Values, out interface{}) error {
	fullURL := t.cfg.BaseURL + path
	var body io.Reader
	if params != nil {
		body = strings.NewReader(params.Encode())
	}
	return t.do(ctx, method, fullURL, token, body, out)
}

func (t *Transport) do(ctx context.Context, method, fullURL, token string, body io.Reader, out interface{}) error {
	req, err := http.NewRequestWithContext(ctx, method, fullURL, body)
	if err != nil {
		return &shared.NetworkError{Cause: err, Message: fmt.Sprintf("building request: %v", err)}
	}
	req.Header.Set("Accept", contentTypeJSON)
	req.Header.Set("User-Agent", t.cfg.UserAgent)
	if token != "" {
		req.Header.Set("X-Auth-Token", token)
	}
	if body != nil {
		req.Header.Set("Content-Type", contentTypeForm)
	}

	reqInfo := shared.RequestInfo{Method: method, URL: fullURL}

	resp, err := t.httpClient.Do(req)
	if err != nil {
		return &shared.NetworkError{Cause: err, Message: err.Error()}
	}
	defer func() { _ = resp.Body.Close() }() //nolint:errcheck

	rawBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return &shared.NetworkError{Cause: err, Message: "reading response body: " + err.Error()}
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if out != nil && len(rawBody) > 0 {
			if jsonErr := json.Unmarshal(rawBody, out); jsonErr != nil {
				return &shared.NetworkError{
					Message: fmt.Sprintf("decoding response: %v", jsonErr),
				}
			}
		}
		return nil
	}

	var errBody shared.APIErrorBody
	if jsonErr := json.Unmarshal(rawBody, &errBody); jsonErr != nil {
		// best-effort parse; proceed with empty errBody
		_ = jsonErr
	}
	return shared.NewAPIError(reqInfo, resp, errBody, string(rawBody))
}

// PostJSON performs an authenticated POST with a JSON body.
func (t *Transport) PostJSON(ctx context.Context, path, token string, body, out interface{}) error {
	b, err := json.Marshal(body)
	if err != nil {
		return &shared.NetworkError{Message: "marshalling request body: " + err.Error()}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.cfg.BaseURL+path, bytes.NewReader(b))
	if err != nil {
		return &shared.NetworkError{Cause: err}
	}
	req.Header.Set("Accept", contentTypeJSON)
	req.Header.Set("Content-Type", contentTypeJSON)
	req.Header.Set("User-Agent", t.cfg.UserAgent)
	if token != "" {
		req.Header.Set("X-Auth-Token", token)
	}

	reqInfo := shared.RequestInfo{Method: http.MethodPost, URL: t.cfg.BaseURL + path}

	resp, err := t.httpClient.Do(req)
	if err != nil {
		return &shared.NetworkError{Cause: err}
	}
	defer func() { _ = resp.Body.Close() }() //nolint:errcheck

	rawBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return &shared.NetworkError{Cause: err, Message: "reading response body: " + err.Error()}
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if out != nil {
			if jsonErr := json.Unmarshal(rawBody, out); jsonErr != nil {
				_ = jsonErr // best-effort decode
			}
		}
		return nil
	}

	var errBody shared.APIErrorBody
	if jsonErr := json.Unmarshal(rawBody, &errBody); jsonErr != nil {
		_ = jsonErr
	}
	return shared.NewAPIError(reqInfo, resp, errBody, string(rawBody))
}
