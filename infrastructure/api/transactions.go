package api

import (
	"context"

	"github.com/iamkanishka/currencycloud-client-go/domain/transaction"
	httpinfra "github.com/iamkanishka/currencycloud-client-go/infrastructure/http"
)

// TransactionAdapter implements transaction.Repository.
type TransactionAdapter struct{ base }

// NewTransactionAdapter constructs a TransactionAdapter.
func NewTransactionAdapter(b base) *TransactionAdapter { return &TransactionAdapter{b} }

var _ transaction.Repository = (*TransactionAdapter)(nil)

// Get retrieves a single transaction by UUID.
func (a *TransactionAdapter) Get(ctx context.Context, id string) (*transaction.Transaction, error) {
	var out transaction.Transaction
	return &out, a.get(ctx, "/v2/transactions/"+id, nil, &out)
}

// Find searches transactions with filter criteria.
func (a *TransactionAdapter) Find(ctx context.Context, p transaction.FilterParams) (*transaction.List, error) {
	var out transaction.List
	return &out, a.get(ctx, "/v2/transactions/find", httpinfra.StructToValues(p), &out)
}
