// Package webhook defines the Webhook bounded context — event verification and parsing.
package webhook

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"
)

// MaxAge is the maximum age of a webhook timestamp before rejection (replay protection).
const MaxAge = 5 * time.Minute

// Sentinel errors returned by Verify.
var (
	// ErrInvalidSignature is returned when the HMAC signature does not match.
	ErrInvalidSignature = errors.New("currencycloud: invalid webhook signature")
	// ErrTimestampTooOld is returned when the webhook timestamp exceeds MaxAge.
	ErrTimestampTooOld = errors.New("currencycloud: webhook timestamp too old")
	// ErrMissingHeaders is returned when required HMAC headers are absent.
	ErrMissingHeaders = errors.New("currencycloud: missing X-HMAC-Signature or X-HMAC-Timestamp header")
)

// Payload is the top-level structure of a Currencycloud webhook delivery.
type Payload struct {
	Header Header                 `json:"header"`
	Body   map[string]interface{} `json:"body"`
}

// Header contains event metadata from the webhook.
type Header struct {
	MessageType      string `json:"message_type"`
	NotificationType string `json:"notification_type"`
	Version          int    `json:"version"`
}

// Entity extracts the first entity from the webhook body map.
func (p *Payload) Entity() interface{} {
	for _, v := range p.Body {
		return v
	}
	return nil
}

// Verify verifies the HMAC-SHA256 signature of an incoming webhook delivery.
func Verify(signature, timestamp string, rawBody []byte, hmacKey string) error {
	if signature == "" || timestamp == "" {
		return ErrMissingHeaders
	}
	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return ErrMissingHeaders
	}
	if time.Since(time.Unix(ts, 0)).Abs() > MaxAge {
		return ErrTimestampTooOld
	}
	if !hmac.Equal([]byte(ComputeSignature(hmacKey, timestamp, rawBody)), []byte(signature)) {
		return ErrInvalidSignature
	}
	return nil
}

// ComputeSignature computes the expected HMAC-SHA256 signature for a payload.
// Useful for generating test fixtures.
func ComputeSignature(hmacKey, timestamp string, rawBody []byte) string {
	message := append([]byte(timestamp), rawBody...)
	mac := hmac.New(sha256.New, []byte(hmacKey))
	mac.Write(message)
	return hex.EncodeToString(mac.Sum(nil))
}

// Parse decodes a raw webhook body into a Payload. Always call Verify first.
func Parse(rawBody []byte) (*Payload, error) {
	var p Payload
	if err := json.Unmarshal(rawBody, &p); err != nil {
		return nil, fmt.Errorf("webhook: parsing: %w", err)
	}
	return &p, nil
}
