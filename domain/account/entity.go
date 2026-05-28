// Package account defines the Account bounded context.
package account

import "context"

// Account is the root aggregate for a Currencycloud account (house or sub-account).
type Account struct {
	ID                         string `json:"id"`
	LegalEntityType            string `json:"legal_entity_type"`
	AccountName                string `json:"account_name"`
	Brand                      string `json:"brand"`
	YourReference              string `json:"your_reference"`
	Status                     string `json:"status"`
	Street                     string `json:"street"`
	City                       string `json:"city"`
	StateOrProvince            string `json:"state_or_province"`
	Country                    string `json:"country"`
	PostalCode                 string `json:"postal_code"`
	SpreadTable                string `json:"spread_table"`
	CreatedAt                  string `json:"created_at"`
	UpdatedAt                  string `json:"updated_at"`
	IdentificationType         string `json:"identification_type"`
	IdentificationValue        string `json:"identification_value"`
	ShortReference             string `json:"short_reference"`
	APITrading                 bool   `json:"api_trading"`
	OnlineTrading              bool   `json:"online_trading"`
	PhoneTrading               bool   `json:"phone_trading"`
	ProcessThirdPartyFunds     bool   `json:"process_third_party_funds"`
	SettlementType             string `json:"settlement_type"`
	TermsAndConditionsAccepted *bool  `json:"terms_and_conditions_accepted"`
}

// List is a paginated collection of accounts.
type List struct {
	Accounts   []Account   `json:"accounts"`
	Pagination interface{} `json:"pagination"`
}

// CreateParams holds data required to create a sub-account.
type CreateParams struct {
	AccountName                string `form:"account_name"`
	LegalEntityType            string `form:"legal_entity_type"`
	YourReference              string `form:"your_reference,omitempty"`
	Status                     string `form:"status,omitempty"`
	Street                     string `form:"street,omitempty"`
	City                       string `form:"city,omitempty"`
	StateOrProvince            string `form:"state_or_province,omitempty"`
	Country                    string `form:"country,omitempty"`
	PostalCode                 string `form:"postal_code,omitempty"`
	SpreadTable                string `form:"spread_table,omitempty"`
	IdentificationType         string `form:"identification_type,omitempty"`
	IdentificationValue        string `form:"identification_value,omitempty"`
	TermsAndConditionsAccepted string `form:"terms_and_conditions_accepted,omitempty"`
}

// UpdateParams holds fields that may be updated on an existing account.
type UpdateParams struct {
	AccountName     string `form:"account_name,omitempty"`
	YourReference   string `form:"your_reference,omitempty"`
	Status          string `form:"status,omitempty"`
	Street          string `form:"street,omitempty"`
	City            string `form:"city,omitempty"`
	StateOrProvince string `form:"state_or_province,omitempty"`
	Country         string `form:"country,omitempty"`
	PostalCode      string `form:"postal_code,omitempty"`
	SpreadTable     string `form:"spread_table,omitempty"`
}

// FilterParams are the search criteria accepted by Find.
type FilterParams struct {
	AccountName   string `form:"account_name,omitempty"`
	Brand         string `form:"brand,omitempty"`
	YourReference string `form:"your_reference,omitempty"`
	Status        string `form:"status,omitempty"`
	Country       string `form:"country,omitempty"`
	SpreadTable   string `form:"spread_table,omitempty"`
	Page          string `form:"page,omitempty"`
	PerPage       string `form:"per_page,omitempty"`
	Order         string `form:"order,omitempty"`
	OrderAscDesc  string `form:"order_asc_desc,omitempty"`
}

// Repository defines the port that infrastructure must satisfy.
type Repository interface {
	Create(ctx context.Context, p CreateParams) (*Account, error)
	Get(ctx context.Context, id string) (*Account, error)
	Update(ctx context.Context, id string, p UpdateParams) (*Account, error)
	Find(ctx context.Context, p FilterParams) (*List, error)
	Current(ctx context.Context) (*Account, error)
	GetPaymentChargesSettings(ctx context.Context, id string) (map[string]interface{}, error)
	ManagePaymentChargesSettings(ctx context.Context, id string, params map[string]string) (map[string]interface{}, error)
	AcceptTermsOfUse(ctx context.Context, id string) (map[string]interface{}, error)
}
