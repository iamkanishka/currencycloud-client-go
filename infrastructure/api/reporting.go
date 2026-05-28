package api

import (
	"context"

	"github.com/iamkanishka/currencycloud-client-go/domain/reporting"
	httpinfra "github.com/iamkanishka/currencycloud-client-go/infrastructure/http"
)

// ReportingAdapter implements reporting.Repository.
type ReportingAdapter struct{ base }

// NewReportingAdapter constructs a ReportingAdapter.
func NewReportingAdapter(b base) *ReportingAdapter { return &ReportingAdapter{b} }

var _ reporting.Repository = (*ReportingAdapter)(nil)

// CreateConversionReport requests generation of a conversion report.
func (a *ReportingAdapter) CreateConversionReport(ctx context.Context, params map[string]string) (*reporting.Report, error) {
	var out reporting.Report
	return &out, a.post(ctx, "/v2/reports/conversions/create", httpinfra.FromMap(params), &out)
}

// GetConversionReport retrieves a conversion report by UUID.
func (a *ReportingAdapter) GetConversionReport(ctx context.Context, id string) (*reporting.Report, error) {
	var out reporting.Report
	return &out, a.get(ctx, "/v2/reports/conversions/"+id, nil, &out)
}

// FindConversionReports finds conversion reports matching filter criteria.
func (a *ReportingAdapter) FindConversionReports(ctx context.Context, params map[string]string) (map[string]interface{}, error) {
	var out map[string]interface{}
	return out, a.get(ctx, "/v2/reports/conversions/find", httpinfra.FromMap(params), &out)
}

// CreatePaymentReport requests generation of a payment report.
func (a *ReportingAdapter) CreatePaymentReport(ctx context.Context, params map[string]string) (*reporting.Report, error) {
	var out reporting.Report
	return &out, a.post(ctx, "/v2/reports/payments/create", httpinfra.FromMap(params), &out)
}

// GetPaymentReport retrieves a payment report by UUID.
func (a *ReportingAdapter) GetPaymentReport(ctx context.Context, id string) (*reporting.Report, error) {
	var out reporting.Report
	return &out, a.get(ctx, "/v2/reports/payments/"+id, nil, &out)
}

// FindPaymentReports finds payment reports matching filter criteria.
func (a *ReportingAdapter) FindPaymentReports(ctx context.Context, params map[string]string) (map[string]interface{}, error) {
	var out map[string]interface{}
	return out, a.get(ctx, "/v2/reports/payments/find", httpinfra.FromMap(params), &out)
}
