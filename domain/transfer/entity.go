// Package transfer defines the Transfer bounded context — intra-platform fund movements.
package transfer

import "context"

// Transfer is the root aggregate for moving funds between accounts (no FX).
type Transfer struct {
	ID                   string `json:"id"`
	ShortReference       string `json:"short_reference"`
	SourceAccountID      string `json:"source_account_id"`
	DestinationAccountID string `json:"destination_account_id"`
	Currency             string `json:"currency"`
	Amount               string `json:"amount"`
	Status               string `json:"status"`
	Reason               string `json:"reason"`
	CreatedAt            string `json:"created_at"`
	UpdatedAt            string `json:"updated_at"`
}

// List is a paginated collection of transfers.
type List struct {
	Transfers  []Transfer  `json:"transfers"`
	Pagination interface{} `json:"pagination"`
}

// CreateParams holds data for creating a transfer.
type CreateParams struct {
	SourceAccountID      string `form:"source_account_id"`
	DestinationAccountID string `form:"destination_account_id"`
	Currency             string `form:"currency"`
	Amount               string `form:"amount"`
	Reason               string `form:"reason,omitempty"`
	UniqueRequestID      string `form:"unique_request_id,omitempty"`
}

// FilterParams are the search criteria accepted by Find.
type FilterParams struct {
	ShortReference       string `form:"short_reference,omitempty"`
	SourceAccountID      string `form:"source_account_id,omitempty"`
	DestinationAccountID string `form:"destination_account_id,omitempty"`
	Currency             string `form:"currency,omitempty"`
	Status               string `form:"status,omitempty"`
	UniqueRequestID      string `form:"unique_request_id,omitempty"`
	Page                 string `form:"page,omitempty"`
	PerPage              string `form:"per_page,omitempty"`
	Order                string `form:"order,omitempty"`
	OrderAscDesc         string `form:"order_asc_desc,omitempty"`
}

// Repository defines the port that infrastructure must satisfy.
type Repository interface {
	Create(ctx context.Context, p CreateParams) (*Transfer, error)
	Get(ctx context.Context, id string) (*Transfer, error)
	Find(ctx context.Context, p FilterParams) (*List, error)
	Cancel(ctx context.Context, id string) (*Transfer, error)
}
