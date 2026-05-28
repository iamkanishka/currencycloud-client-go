package api

import (
	"context"
	"net/url"

	"github.com/iamkanishka/currencycloud-client-go/domain/funding"
	httpinfra "github.com/iamkanishka/currencycloud-client-go/infrastructure/http"
)

// FundingAdapter implements funding.Repository.
type FundingAdapter struct{ base }

// NewFundingAdapter constructs a FundingAdapter.
func NewFundingAdapter(b base) *FundingAdapter { return &FundingAdapter{b} }

var _ funding.Repository = (*FundingAdapter)(nil)

// FindFundingAccounts returns the SSIs for the authenticated account.
func (a *FundingAdapter) FindFundingAccounts(ctx context.Context, p funding.FilterParams) (*funding.List, error) {
	var out funding.List
	return &out, a.get(ctx, "/v2/funding_accounts/find", httpinfra.StructToValues(p), &out)
}

// GetFundingTransaction retrieves an approved inbound funding transaction.
func (a *FundingAdapter) GetFundingTransaction(ctx context.Context, id string) (map[string]interface{}, error) {
	var out map[string]interface{}
	return out, a.get(ctx, "/v2/funding_accounts/transactions/"+id, nil, &out)
}

// GetSenderDetails retrieves sender information for an inbound transaction.
func (a *FundingAdapter) GetSenderDetails(ctx context.Context, id string) (*funding.SenderDetails, error) {
	var out funding.SenderDetails
	return &out, a.get(ctx, "/v2/funding_accounts/sender_details/"+id, nil, &out)
}

// EmulateInboundFunds simulates an inbound fund receipt (Demo only).
func (a *FundingAdapter) EmulateInboundFunds(ctx context.Context, currency, amount, accountID string) (map[string]interface{}, error) {
	params := url.Values{"currency": {currency}, "amount": {amount}}
	if accountID != "" {
		params.Set("account_id", accountID)
	}
	var out map[string]interface{}
	return out, a.post(ctx, "/v2/funding_accounts/emulate_funds", params, &out)
}

// ApproveTransaction approves a pending inbound transaction.
func (a *FundingAdapter) ApproveTransaction(ctx context.Context, id string) (map[string]interface{}, error) {
	var out map[string]interface{}
	return out, a.post(ctx, "/v2/funding_accounts/transactions/"+id+"/approve", url.Values{}, &out)
}

// RejectTransaction rejects a pending inbound transaction.
func (a *FundingAdapter) RejectTransaction(ctx context.Context, id string) (map[string]interface{}, error) {
	var out map[string]interface{}
	return out, a.post(ctx, "/v2/funding_accounts/transactions/"+id+"/reject", url.Values{}, &out)
}
