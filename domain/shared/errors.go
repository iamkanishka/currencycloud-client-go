// Package shared contains value objects, error types, and primitives
// shared across all domain bounded contexts.
package shared

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// FieldError is a single per-field validation error returned by the API.
type FieldError struct {
	Field   string         `json:"-"`
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Params  map[string]any `json:"params"`
}

// String returns "field: message (code)".
func (e FieldError) String() string {
	return fmt.Sprintf("%s: %s (%s)", e.Field, e.Message, e.Code)
}

// RequestInfo captures metadata about the outgoing request.
type RequestInfo struct {
	Method string
	URL    string
	Params map[string]string
}

// ResponseInfo captures metadata about the server response.
type ResponseInfo struct {
	StatusCode int
	RequestID  string
	Date       string
}

// APIError is the base error type embedded by all concrete API error types.
// Use errors.As to match a specific subtype:
//
//	var e *shared.BadRequestError
//	if errors.As(err, &e) { ... }
type APIError struct {
	Request  RequestInfo
	Response ResponseInfo
	Errors   []FieldError
	RawBody  string
}

func (e *APIError) Error() string {
	if len(e.Errors) == 0 {
		return fmt.Sprintf("APIError HTTP %d (request-id: %s)",
			e.Response.StatusCode, e.Response.RequestID)
	}
	msgs := make([]string, len(e.Errors))
	for i, fe := range e.Errors {
		msgs[i] = fe.String()
	}
	return fmt.Sprintf("APIError HTTP %d: %s",
		e.Response.StatusCode, strings.Join(msgs, "; "))
}

// Diagnostic returns a human-readable multi-line diagnostic string for logging.
func (e *APIError) Diagnostic() string {
	var b strings.Builder
	fmt.Fprintf(&b, "---\nrequest:\n  method: %s\n  url: %s\n",
		e.Request.Method, e.Request.URL)
	fmt.Fprintf(&b, "response:\n  status_code: %d\n  request_id: %s\n  date: %s\n",
		e.Response.StatusCode, e.Response.RequestID, e.Response.Date)
	if len(e.Errors) > 0 {
		fmt.Fprintf(&b, "errors:\n")
		for _, fe := range e.Errors {
			fmt.Fprintf(&b, "  - field: %s\n    code: %s\n    message: %s\n",
				fe.Field, fe.Code, fe.Message)
		}
	}
	return b.String()
}

// AuthenticationError is returned on HTTP 401 — bad credentials or locked account.
type AuthenticationError struct{ APIError }

func (e *AuthenticationError) Error() string {
	return "AuthenticationError: " + e.APIError.Error()
}

// ForbiddenError is returned on HTTP 403 — insufficient permissions.
type ForbiddenError struct{ APIError }

func (e *ForbiddenError) Error() string { return "ForbiddenError: " + e.APIError.Error() }

// BadRequestError is returned on HTTP 400 — validation failures.
// Inspect Errors for per-field details.
type BadRequestError struct{ APIError }

func (e *BadRequestError) Error() string { return "BadRequestError: " + e.APIError.Error() }

// NotFoundError is returned on HTTP 404 — resource does not exist.
type NotFoundError struct{ APIError }

func (e *NotFoundError) Error() string { return "NotFoundError: " + e.APIError.Error() }

// TooManyRequestsError is returned on HTTP 429 — rate limited.
// Check RetryAfter (seconds) before retrying.
type TooManyRequestsError struct {
	APIError
	RetryAfter int
}

func (e *TooManyRequestsError) Error() string {
	return fmt.Sprintf("TooManyRequestsError: retry after %ds — %s",
		e.RetryAfter, e.APIError.Error())
}

// InternalServerError is returned on HTTP 5xx.
type InternalServerError struct{ APIError }

func (e *InternalServerError) Error() string {
	return "InternalServerError: " + e.APIError.Error()
}

// NetworkError is returned on transport failures (DNS, timeout, connection reset).
type NetworkError struct {
	Cause   error
	Message string
}

func (e *NetworkError) Error() string {
	if e.Message != "" {
		return "NetworkError: " + e.Message
	}
	if e.Cause != nil {
		return "NetworkError: " + e.Cause.Error()
	}
	return "NetworkError"
}

// Unwrap returns the underlying cause for errors.Is/As chaining.
func (e *NetworkError) Unwrap() error { return e.Cause }

// UnexpectedError wraps any HTTP status not covered by the concrete types above.
type UnexpectedError struct{ APIError }

func (e *UnexpectedError) Error() string { return "UnexpectedError: " + e.APIError.Error() }

// IsRetryable reports whether err is a transient error worth retrying.
// NetworkError, InternalServerError, and TooManyRequestsError are retryable.
func IsRetryable(err error) bool {
	var netErr *NetworkError
	var srvErr *InternalServerError
	var rateErr *TooManyRequestsError
	return errors.As(err, &netErr) ||
		errors.As(err, &srvErr) ||
		errors.As(err, &rateErr)
}

// APIErrorBody is the raw JSON shape of a Currencycloud error response.
type APIErrorBody struct {
	ErrorCode     string                   `json:"error_code"`
	ErrorMessages map[string][]FieldErrRaw `json:"error_messages"`
}

// FieldErrRaw is the raw JSON shape of a single field-level error.
type FieldErrRaw struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Params  map[string]any `json:"params"`
}

// NewAPIError constructs the correct concrete error type from an HTTP response.
func NewAPIError(req RequestInfo, resp *http.Response, body APIErrorBody, rawBody string) error {
	fields := extractFieldErrors(body)
	retryAfter := parseRetryAfter(resp)
	base := APIError{
		Request: req,
		Response: ResponseInfo{
			StatusCode: resp.StatusCode,
			RequestID:  resp.Header.Get("X-Request-Id"),
			Date:       resp.Header.Get("Date"),
		},
		Errors:  fields,
		RawBody: rawBody,
	}
	switch resp.StatusCode {
	case http.StatusUnauthorized:
		return &AuthenticationError{base}
	case http.StatusForbidden:
		return &ForbiddenError{base}
	case http.StatusBadRequest:
		return &BadRequestError{base}
	case http.StatusNotFound:
		return &NotFoundError{base}
	case http.StatusTooManyRequests:
		return &TooManyRequestsError{APIError: base, RetryAfter: retryAfter}
	default:
		if resp.StatusCode >= 500 {
			return &InternalServerError{base}
		}
		return &UnexpectedError{base}
	}
}

func extractFieldErrors(body APIErrorBody) []FieldError {
	var out []FieldError
	for field, errs := range body.ErrorMessages {
		for _, e := range errs {
			out = append(out, FieldError{
				Field: field, Code: e.Code, Message: e.Message, Params: e.Params,
			})
		}
	}
	return out
}

func parseRetryAfter(resp *http.Response) int {
	val := resp.Header.Get("Retry-After")
	if val == "" {
		return 60
	}
	var n int
	if _, err := fmt.Sscanf(val, "%d", &n); err == nil {
		return n
	}
	return 60
}
