package unit_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/iamkanishka/currencycloud-client-go/domain/webhook"
)

const testKey = "test-hmac-secret-key-abc123"

func ts() string { return fmt.Sprintf("%d", time.Now().Unix()) }

func TestWebhook_ValidSignature(t *testing.T) {
	payload := []byte(`{"header":{"message_type":"payment_completed"}}`)
	timestamp := ts()
	sig := webhook.ComputeSignature(testKey, timestamp, payload)
	if err := webhook.Verify(sig, timestamp, payload, testKey); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestWebhook_InvalidSignature(t *testing.T) {
	payload := []byte(`{}`)
	timestamp := ts()
	err := webhook.Verify("bad-sig", timestamp, payload, testKey)
	if !errors.Is(err, webhook.ErrInvalidSignature) {
		t.Errorf("expected ErrInvalidSignature, got: %v", err)
	}
}

func TestWebhook_ExpiredTimestamp(t *testing.T) {
	payload := []byte(`{}`)
	old := fmt.Sprintf("%d", time.Now().Add(-10*time.Minute).Unix())
	sig := webhook.ComputeSignature(testKey, old, payload)
	err := webhook.Verify(sig, old, payload, testKey)
	if !errors.Is(err, webhook.ErrTimestampTooOld) {
		t.Errorf("expected ErrTimestampTooOld, got: %v", err)
	}
}

func TestWebhook_MissingSignature(t *testing.T) {
	err := webhook.Verify("", ts(), []byte("body"), testKey)
	if !errors.Is(err, webhook.ErrMissingHeaders) {
		t.Errorf("expected ErrMissingHeaders, got: %v", err)
	}
}

func TestWebhook_MissingTimestamp(t *testing.T) {
	err := webhook.Verify("sig", "", []byte("body"), testKey)
	if !errors.Is(err, webhook.ErrMissingHeaders) {
		t.Errorf("expected ErrMissingHeaders, got: %v", err)
	}
}

func TestWebhook_TamperedBody(t *testing.T) {
	payload := []byte(`{"header":{"message_type":"payment_completed"}}`)
	timestamp := ts()
	sig := webhook.ComputeSignature(testKey, timestamp, payload)
	// gocritic appendAssign: copy payload before appending
	tampered := make([]byte, len(payload), len(payload)+6)
	copy(tampered, payload)
	tampered = append(tampered, []byte(" extra")...)
	err := webhook.Verify(sig, timestamp, tampered, testKey)
	if !errors.Is(err, webhook.ErrInvalidSignature) {
		t.Errorf("expected ErrInvalidSignature for tampered body, got: %v", err)
	}
}

func TestWebhook_Parse(t *testing.T) {
	raw := []byte(`{"header":{"message_type":"payment_completed","notification_type":"payment","version":2},"body":{"payment":{"id":"abc"}}}`)
	p, err := webhook.Parse(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Header.MessageType != "payment_completed" {
		t.Errorf("expected payment_completed, got %s", p.Header.MessageType)
	}
	if p.Header.Version != 2 {
		t.Errorf("expected version 2, got %d", p.Header.Version)
	}
	if p.Entity() == nil {
		t.Error("expected non-nil entity")
	}
}

func TestWebhook_ParseInvalid(t *testing.T) {
	if _, err := webhook.Parse([]byte("not json")); err == nil {
		t.Error("expected error for invalid JSON")
	}
}

func TestWebhook_SignatureDeterministic(t *testing.T) {
	payload := []byte("test")
	timestamp := "1704067200"
	sig1 := webhook.ComputeSignature(testKey, timestamp, payload)
	sig2 := webhook.ComputeSignature(testKey, timestamp, payload)
	if sig1 != sig2 {
		t.Error("signatures should be deterministic")
	}
}
