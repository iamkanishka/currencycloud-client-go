// Package funding defines the Funding bounded context — inbound funds and SSIs.
package funding

import "context"

// Account represents a Standard Settlement Instruction (SSI) —
// the bank details clients send funds to.
type Account struct {
	ID                string `json:"id"`
	AccountID         string `json:"account_id"`
	AccountNumber     string `json:"account_number"`
	AccountNumberType string `json:"account_number_type"`
	AccountHolderName string `json:"account_holder_name"`
	BankName          string `json:"bank_name"`
	BankAddress       string `json:"bank_address"`
	BankCountry       string `json:"bank_country"`
	Currency          string `json:"currency"`
	PaymentType       string `json:"payment_type"`
	RoutingCode       string `json:"routing_code"`
	RoutingCodeType   string `json:"routing_code_type"`
}

// List is a paginated collection of funding accounts.
type List struct {
	FundingAccounts []Account   `json:"funding_accounts"`
	Pagination      interface{} `json:"pagination"`
}

// SenderDetails holds enriched sender information for compliance.
type SenderDetails struct {
	ID       string                 `json:"id"`
	Amount   string                 `json:"amount"`
	Currency string                 `json:"currency"`
	Sender   map[string]interface{} `json:"sender"`
}

// FilterParams are the search criteria accepted by FindFundingAccounts.
type FilterParams struct {
	Currency    string `form:"currency,omitempty"`
	AccountID   string `form:"account_id,omitempty"`
	PaymentType string `form:"payment_type,omitempty"`
	Page        string `form:"page,omitempty"`
	PerPage     string `form:"per_page,omitempty"`
}

// Repository defines the port that infrastructure must satisfy.
type Repository interface {
	FindFundingAccounts(ctx context.Context, p FilterParams) (*List, error)
	GetFundingTransaction(ctx context.Context, id string) (map[string]interface{}, error)
	GetSenderDetails(ctx context.Context, id string) (*SenderDetails, error)
	EmulateInboundFunds(ctx context.Context, currency, amount, accountID string) (map[string]interface{}, error)
	ApproveTransaction(ctx context.Context, id string) (map[string]interface{}, error)
	RejectTransaction(ctx context.Context, id string) (map[string]interface{}, error)
}
