package api

import (
	"context"
	"net/url"

	"github.com/iamkanishka/currencycloud-client-go/domain/balance"
	httpinfra "github.com/iamkanishka/currencycloud-client-go/infrastructure/http"
)

// BalanceAdapter implements balance.Repository.
type BalanceAdapter struct{ base }

// NewBalanceAdapter constructs a BalanceAdapter.
func NewBalanceAdapter(b base) *BalanceAdapter { return &BalanceAdapter{b} }

var _ balance.Repository = (*BalanceAdapter)(nil)

// Get retrieves the balance for a single currency.
func (a *BalanceAdapter) Get(ctx context.Context, currency string) (*balance.Balance, error) {
	var out balance.Balance
	return &out, a.get(ctx, "/v2/balances/"+currency, nil, &out)
}

// Find returns all balances with optional filters.
func (a *BalanceAdapter) Find(ctx context.Context, p balance.FilterParams) (*balance.List, error) {
	var out balance.List
	return &out, a.get(ctx, "/v2/balances/find", httpinfra.StructToValues(p), &out)
}

// TopUpMargin tops up the margin balance for the account.
func (a *BalanceAdapter) TopUpMargin(ctx context.Context, currency, amount string) (map[string]interface{}, error) {
	var out map[string]interface{}
	return out, a.post(ctx, "/v2/balances/top_up_margin",
		url.Values{"currency": {currency}, "amount": {amount}}, &out)
}
