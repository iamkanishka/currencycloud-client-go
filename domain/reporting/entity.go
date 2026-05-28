// Package reporting defines the Reporting bounded context — async report generation.
package reporting

import "context"

// Report represents an async-generated conversion or payment report.
// Poll until Status is "completed" or "failed".
type Report struct {
	ID            string `json:"id"`
	Status        string `json:"status"`
	Description   string `json:"description"`
	FailureReason string `json:"failure_reason"`
	ExpiresAt     string `json:"expires_at"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}

// Repository defines the port that infrastructure must satisfy.
type Repository interface {
	CreateConversionReport(ctx context.Context, params map[string]string) (*Report, error)
	GetConversionReport(ctx context.Context, id string) (*Report, error)
	FindConversionReports(ctx context.Context, params map[string]string) (map[string]interface{}, error)
	CreatePaymentReport(ctx context.Context, params map[string]string) (*Report, error)
	GetPaymentReport(ctx context.Context, id string) (*Report, error)
	FindPaymentReports(ctx context.Context, params map[string]string) (map[string]interface{}, error)
}
