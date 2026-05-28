package api

import (
	"context"
	"net/url"

	"github.com/iamkanishka/currencycloud-client-go/domain/payment"
	httpinfra "github.com/iamkanishka/currencycloud-client-go/infrastructure/http"
)

// PaymentAdapter implements payment.Repository.
type PaymentAdapter struct{ base }

// NewPaymentAdapter constructs a PaymentAdapter.
func NewPaymentAdapter(b base) *PaymentAdapter { return &PaymentAdapter{b} }

var _ payment.Repository = (*PaymentAdapter)(nil)

// Create creates an outbound payment.
func (a *PaymentAdapter) Create(ctx context.Context, p payment.CreateParams) (*payment.Payment, error) {
	var out payment.Payment
	return &out, a.post(ctx, "/v2/payments/create", httpinfra.StructToValues(p), &out)
}

// Get retrieves a payment by UUID.
func (a *PaymentAdapter) Get(ctx context.Context, id string) (*payment.Payment, error) {
	var out payment.Payment
	return &out, a.get(ctx, "/v2/payments/"+id, nil, &out)
}

// Find searches payments with filter criteria.
func (a *PaymentAdapter) Find(ctx context.Context, p payment.FilterParams) (*payment.List, error) {
	var out payment.List
	return &out, a.post(ctx, "/v2/payments/find", httpinfra.StructToValues(p), &out)
}

// Update updates a pending payment.
func (a *PaymentAdapter) Update(ctx context.Context, id string, params map[string]string) (*payment.Payment, error) {
	var out payment.Payment
	return &out, a.post(ctx, "/v2/payments/update/"+id, httpinfra.FromMap(params), &out)
}

// Delete deletes a pending payment.
func (a *PaymentAdapter) Delete(ctx context.Context, id string) (*payment.Payment, error) {
	var out payment.Payment
	return &out, a.post(ctx, "/v2/payments/delete/"+id, url.Values{}, &out)
}

// Validate validates payment details without creating the payment.
func (a *PaymentAdapter) Validate(ctx context.Context, p payment.CreateParams) (*payment.ValidateResult, error) {
	var out payment.ValidateResult
	return &out, a.post(ctx, "/v2/payments/validate", httpinfra.StructToValues(p), &out)
}

// Authorise authorises  one or more payments. //nolint:misspell
func (a *PaymentAdapter) Authorise(ctx context.Context, ids []string) (map[string]interface{}, error) { //nolint:misspell
	params := url.Values{}
	for _, id := range ids {
		params.Add("payment_ids[]", id)
	}
	var out map[string]interface{}
	return out, a.post(ctx, "/v2/payments/authorise", params, &out) //nolint:misspell
}

// GetConfirmation returns the settlement confirmation for a completed payment.
func (a *PaymentAdapter) GetConfirmation(ctx context.Context, id string) (*payment.Confirmation, error) {
	var out payment.Confirmation
	return &out, a.get(ctx, "/v2/payments/"+id+"/confirmation", nil, &out)
}

// GetSubmission returns the raw SWIFT MT103/pacs.008 for a priority payment.
func (a *PaymentAdapter) GetSubmission(ctx context.Context, id string) (*payment.Submission, error) {
	var out payment.Submission
	return &out, a.get(ctx, "/v2/payments/"+id+"/submission", nil, &out)
}

// GetTracking returns live tracking information for a payment.
func (a *PaymentAdapter) GetTracking(ctx context.Context, id string) (*payment.Tracking, error) {
	var out payment.Tracking
	return &out, a.get(ctx, "/v2/payments/"+id+"/tracking_info", nil, &out)
}

// GetDeliveryDate returns the expected delivery date for a payment.
func (a *PaymentAdapter) GetDeliveryDate(ctx context.Context, p payment.DeliveryDateParams) (*payment.DeliveryDate, error) {
	var out payment.DeliveryDate
	return &out, a.get(ctx, "/v2/payments/payment_delivery_date", httpinfra.StructToValues(p), &out)
}

// QuoteFee returns a fee quote for the given payment parameters.
func (a *PaymentAdapter) QuoteFee(ctx context.Context, params map[string]string) (map[string]interface{}, error) {
	var out map[string]interface{}
	return out, a.post(ctx, "/v2/payments/fee_collection_quotes", httpinfra.FromMap(params), &out)
}

// GetFeeRules returns the fee collection rules configured for the account.
func (a *PaymentAdapter) GetFeeRules(ctx context.Context, params map[string]string) (map[string]interface{}, error) {
	var out map[string]interface{}
	return out, a.get(ctx, "/v2/payments/fee_collection_rules", httpinfra.FromMap(params), &out)
}

// AssignFeeRule assigns a fee rule to an account.
func (a *PaymentAdapter) AssignFeeRule(ctx context.Context, params map[string]string) (map[string]interface{}, error) {
	var out map[string]interface{}
	return out, a.post(ctx, "/v2/payments/fee_collection_rules", httpinfra.FromMap(params), &out)
}

// UnassignFeeRule removes a fee rule from an account.
func (a *PaymentAdapter) UnassignFeeRule(ctx context.Context, params map[string]string) (map[string]interface{}, error) {
	var out map[string]interface{}
	return out, a.post(ctx, "/v2/payments/fee_collection_rules/delete", httpinfra.FromMap(params), &out)
}

// ResendNotification re-fires the webhook/email notification for a payment.
func (a *PaymentAdapter) ResendNotification(ctx context.Context, id string) (map[string]interface{}, error) {
	var out map[string]interface{}
	return out, a.post(ctx, "/v2/payments/"+id+"/resend_notification", url.Values{}, &out)
}
