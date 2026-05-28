package api

import (
	"context"
	"net/url"

	"github.com/iamkanishka/currencycloud-client-go/domain/transfer"
	httpinfra "github.com/iamkanishka/currencycloud-client-go/infrastructure/http"
)

// TransferAdapter implements transfer.Repository.
type TransferAdapter struct{ base }

// NewTransferAdapter constructs a TransferAdapter.
func NewTransferAdapter(b base) *TransferAdapter { return &TransferAdapter{b} }

var _ transfer.Repository = (*TransferAdapter)(nil)

// Create creates a transfer between two accounts.
func (a *TransferAdapter) Create(ctx context.Context, p transfer.CreateParams) (*transfer.Transfer, error) {
	var out transfer.Transfer
	return &out, a.post(ctx, "/v2/transfers/create", httpinfra.StructToValues(p), &out)
}

// Get retrieves a transfer by UUID.
func (a *TransferAdapter) Get(ctx context.Context, id string) (*transfer.Transfer, error) {
	var out transfer.Transfer
	return &out, a.get(ctx, "/v2/transfers/"+id, nil, &out)
}

// Find searches transfers with filter criteria.
func (a *TransferAdapter) Find(ctx context.Context, p transfer.FilterParams) (*transfer.List, error) {
	var out transfer.List
	return &out, a.post(ctx, "/v2/transfers/find", httpinfra.StructToValues(p), &out)
}

// Cancel cancels a pending transfer.
func (a *TransferAdapter) Cancel(ctx context.Context, id string) (*transfer.Transfer, error) {
	var out transfer.Transfer
	return &out, a.post(ctx, "/v2/transfers/"+id+"/cancel", url.Values{}, &out)
}
