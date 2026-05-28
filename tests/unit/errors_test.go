package unit_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/iamkanishka/currencycloud-client-go/domain/shared"
)

func TestIsRetryable(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{"NetworkError", &shared.NetworkError{Message: "timeout"}, true},
		{"InternalServerError", &shared.InternalServerError{}, true},
		{"TooManyRequestsError", &shared.TooManyRequestsError{RetryAfter: 30}, true},
		{"AuthenticationError", &shared.AuthenticationError{}, false},
		{"ForbiddenError", &shared.ForbiddenError{}, false},
		{"BadRequestError", &shared.BadRequestError{}, false},
		{"NotFoundError", &shared.NotFoundError{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := shared.IsRetryable(tt.err); got != tt.want {
				t.Errorf("IsRetryable(%T) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}

func TestBadRequestError_Error(t *testing.T) {
	err := &shared.BadRequestError{APIError: shared.APIError{
		Response: shared.ResponseInfo{StatusCode: 400},
		Errors:   []shared.FieldError{{Field: "currency", Code: "invalid_format", Message: "Not a valid ISO code"}},
	}}
	msg := err.Error()
	if !strings.Contains(msg, "BadRequestError") {
		t.Errorf("got: %s", msg)
	}
	if !strings.Contains(msg, "currency") {
		t.Errorf("expected field in message: %s", msg)
	}
}

func TestTooManyRequestsError_RetryAfter(t *testing.T) {
	err := &shared.TooManyRequestsError{
		APIError:   shared.APIError{Response: shared.ResponseInfo{StatusCode: 429}},
		RetryAfter: 45,
	}
	if !strings.Contains(err.Error(), "45") {
		t.Errorf("expected 45 in message: %s", err.Error())
	}
}

func TestNetworkError_Unwrap(t *testing.T) {
	inner := &shared.NetworkError{Message: "inner"}
	outer := &shared.NetworkError{Cause: inner}
	// Use errors.Is / errors.As instead of direct pointer comparison (errorlint).
	if !errors.Is(outer, inner) {
		t.Error("errors.Is should find inner via Unwrap chain")
	}
}

func TestAPIError_Diagnostic(t *testing.T) {
	err := &shared.AuthenticationError{APIError: shared.APIError{
		Request:  shared.RequestInfo{Method: "POST", URL: "https://api.example.com/v2/authenticate/api"},
		Response: shared.ResponseInfo{StatusCode: 401, RequestID: "req-456"},
	}}
	diag := err.Diagnostic()
	if !strings.Contains(diag, "POST") {
		t.Errorf("expected method in diagnostic: %s", diag)
	}
	if !strings.Contains(diag, "401") {
		t.Errorf("expected status in diagnostic: %s", diag)
	}
}

func TestFieldError_String(t *testing.T) {
	fe := shared.FieldError{Field: "amount", Code: "is_required", Message: "Amount is required"}
	s := fe.String()
	if !strings.Contains(s, "amount") {
		t.Errorf("expected field name: %s", s)
	}
	if !strings.Contains(s, "is_required") {
		t.Errorf("expected code: %s", s)
	}
}
