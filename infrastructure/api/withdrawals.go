package api

import (
	"context"
	"net/url"

	httpinfra "github.com/iamkanishka/currencycloud-client-go/infrastructure/http"
)

// WithdrawalAccount represents a linked US bank account for ACH pulls.
type WithdrawalAccount struct {
	ID            string `json:"id"`
	AccountName   string `json:"account_name"`
	AccountNumber string `json:"account_number"`
	RoutingCode   string `json:"routing_code"`
	Currency      string `json:"currency"`
	AccountID     string `json:"account_id"`
}

// FindWithdrawalAccountsParams filters the Find endpoint.
type FindWithdrawalAccountsParams struct {
	AccountID string `form:"account_id,omitempty"`
	Page      string `form:"page,omitempty"`
	PerPage   string `form:"per_page,omitempty"`
}

// WithdrawalAdapter handles ACH pull-of-funds from linked US bank accounts.
type WithdrawalAdapter struct{ base }

// NewWithdrawalAdapter constructs a WithdrawalAdapter.
func NewWithdrawalAdapter(b base) *WithdrawalAdapter { return &WithdrawalAdapter{b} }

// Find returns the withdrawal accounts for the account.
func (a *WithdrawalAdapter) Find(ctx context.Context, p FindWithdrawalAccountsParams) (map[string]interface{}, error) {
	var out map[string]interface{}
	return out, a.get(ctx, "/v2/withdrawal_accounts/find", httpinfra.StructToValues(p), &out)
}

// PullFunds initiates an ACH pull from a linked bank account.
func (a *WithdrawalAdapter) PullFunds(ctx context.Context, withdrawalAccountID, reference, amount string) (map[string]interface{}, error) {
	params := url.Values{
		"withdrawal_account_id": {withdrawalAccountID},
		"reference":             {reference},
		"amount":                {amount},
	}
	var out map[string]interface{}
	return out, a.post(ctx, "/v2/withdrawal_accounts/pull_funds", params, &out)
}
