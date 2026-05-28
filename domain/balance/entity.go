// Package balance defines the Balance bounded context.
package balance

import "context"

// Balance is the root aggregate representing a currency balance.
type Balance struct {
	ID        string `json:"id"`
	AccountID string `json:"account_id"`
	Currency  string `json:"currency"`
	Amount    string `json:"amount"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// List is a paginated collection of balances.
type List struct {
	Balances   []Balance   `json:"balances"`
	Pagination interface{} `json:"pagination"`
}

// FilterParams are the search criteria accepted by Find.
type FilterParams struct {
	AmountFrom   string `form:"amount_from,omitempty"`
	AmountTo     string `form:"amount_to,omitempty"`
	AsAtDate     string `form:"as_at_date,omitempty"`
	Scope        string `form:"scope,omitempty"`
	Page         string `form:"page,omitempty"`
	PerPage      string `form:"per_page,omitempty"`
	Order        string `form:"order,omitempty"`
	OrderAscDesc string `form:"order_asc_desc,omitempty"`
}

// Repository defines the port that infrastructure must satisfy.
type Repository interface {
	Get(ctx context.Context, currency string) (*Balance, error)
	Find(ctx context.Context, p FilterParams) (*List, error)
	TopUpMargin(ctx context.Context, currency, amount string) (map[string]interface{}, error)
}
