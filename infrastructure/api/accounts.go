package api

import (
	"context"
	"net/url"

	"github.com/iamkanishka/currencycloud-client-go/domain/account"
	httpinfra "github.com/iamkanishka/currencycloud-client-go/infrastructure/http"
)

// AccountAdapter implements account.Repository via the Currencycloud HTTP API.
type AccountAdapter struct{ base }

// NewAccountAdapter constructs an AccountAdapter.
func NewAccountAdapter(b base) *AccountAdapter { return &AccountAdapter{b} }

var _ account.Repository = (*AccountAdapter)(nil)

// Create creates a new sub-account.
func (a *AccountAdapter) Create(ctx context.Context, p account.CreateParams) (*account.Account, error) {
	var out account.Account
	return &out, a.post(ctx, "/v2/accounts/create", httpinfra.StructToValues(p), &out)
}

// Get retrieves an account by UUID.
func (a *AccountAdapter) Get(ctx context.Context, id string) (*account.Account, error) {
	var out account.Account
	return &out, a.get(ctx, "/v2/accounts/"+id, nil, &out)
}

// Update updates an account.
func (a *AccountAdapter) Update(ctx context.Context, id string, p account.UpdateParams) (*account.Account, error) {
	var out account.Account
	return &out, a.post(ctx, "/v2/accounts/update/"+id, httpinfra.StructToValues(p), &out)
}

// Find searches accounts matching filter criteria.
func (a *AccountAdapter) Find(ctx context.Context, p account.FilterParams) (*account.List, error) {
	var out account.List
	return &out, a.post(ctx, "/v2/accounts/find", httpinfra.StructToValues(p), &out)
}

// Current returns the house account of the authenticated user.
func (a *AccountAdapter) Current(ctx context.Context) (*account.Account, error) {
	var out account.Account
	return &out, a.get(ctx, "/v2/accounts/current", nil, &out)
}

// GetPaymentChargesSettings retrieves payment charge settings.
func (a *AccountAdapter) GetPaymentChargesSettings(ctx context.Context, id string) (map[string]interface{}, error) {
	var out map[string]interface{}
	return out, a.get(ctx, "/v2/accounts/"+id+"/payment_charges_settings", nil, &out)
}

// ManagePaymentChargesSettings updates payment charge settings.
func (a *AccountAdapter) ManagePaymentChargesSettings(
	ctx context.Context, id string, params map[string]string,
) (map[string]interface{}, error) {
	var out map[string]interface{}
	return out, a.post(ctx, "/v2/accounts/"+id+"/payment_charges_settings", httpinfra.FromMap(params), &out)
}

// AcceptTermsOfUse accepts the terms of use for an outsourced-KYC sub-account.
func (a *AccountAdapter) AcceptTermsOfUse(ctx context.Context, id string) (map[string]interface{}, error) {
	var out map[string]interface{}
	return out, a.post(ctx, "/v2/accounts/"+id+"/terms_and_conditions/accept", url.Values{}, &out)
}
