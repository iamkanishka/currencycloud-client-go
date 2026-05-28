// Package transaction defines the Transaction bounded context — unified ledger view.
package transaction

import "context"

// Transaction is the root aggregate — a single ledger entry for any balance event.
type Transaction struct {
	ID                          string `json:"id"`
	AccountID                   string `json:"account_id"`
	Currency                    string `json:"currency"`
	Amount                      string `json:"amount"`
	BalanceAmount               string `json:"balance_amount"`
	Type                        string `json:"type"`
	RelatedEntityType           string `json:"related_entity_type"`
	RelatedEntityID             string `json:"related_entity_id"`
	RelatedEntityShortReference string `json:"related_entity_short_reference"`
	Status                      string `json:"status"`
	Reason                      string `json:"reason"`
	SettlesAt                   string `json:"settles_at"`
	CreatedAt                   string `json:"created_at"`
	UpdatedAt                   string `json:"updated_at"`
	Action                      string `json:"action"`
}

// List is a paginated collection of transactions.
type List struct {
	Transactions []Transaction `json:"transactions"`
	Pagination   interface{}   `json:"pagination"`
}

// FilterParams are the search criteria accepted by Find.
type FilterParams struct {
	Currency          string `form:"currency,omitempty"`
	AmountFrom        string `form:"amount_from,omitempty"`
	AmountTo          string `form:"amount_to,omitempty"`
	Action            string `form:"action,omitempty"`
	RelatedEntityType string `form:"related_entity_type,omitempty"`
	RelatedEntityID   string `form:"related_entity_id,omitempty"`
	Status            string `form:"status,omitempty"`
	Type              string `form:"type,omitempty"`
	Scope             string `form:"scope,omitempty"`
	Page              string `form:"page,omitempty"`
	PerPage           string `form:"per_page,omitempty"`
	Order             string `form:"order,omitempty"`
	OrderAscDesc      string `form:"order_asc_desc,omitempty"`
}

// Repository defines the port that infrastructure must satisfy.
type Repository interface {
	Get(ctx context.Context, id string) (*Transaction, error)
	Find(ctx context.Context, p FilterParams) (*List, error)
}
