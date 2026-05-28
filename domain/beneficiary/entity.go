// Package beneficiary defines the Beneficiary bounded context.
package beneficiary

import "context"

// Beneficiary is the root aggregate representing a payment recipient.
type Beneficiary struct {
	ID                         string   `json:"id"`
	BankAccountHolderName      string   `json:"bank_account_holder_name"`
	Name                       string   `json:"name"`
	Email                      string   `json:"email"`
	PaymentTypes               []string `json:"payment_types"`
	BeneficiaryAddress         []string `json:"beneficiary_address"`
	BeneficiaryCountry         string   `json:"beneficiary_country"`
	BeneficiaryEntityType      string   `json:"beneficiary_entity_type"`
	BeneficiaryCompanyName     string   `json:"beneficiary_company_name"`
	BeneficiaryFirstName       string   `json:"beneficiary_first_name"`
	BeneficiaryLastName        string   `json:"beneficiary_last_name"`
	BeneficiaryCity            string   `json:"beneficiary_city"`
	BeneficiaryPostcode        string   `json:"beneficiary_postcode"`
	BeneficiaryStateOrProvince string   `json:"beneficiary_state_or_province"`
	BeneficiaryDateOfBirth     string   `json:"beneficiary_date_of_birth"`
	BankCountry                string   `json:"bank_country"`
	BankName                   string   `json:"bank_name"`
	BankAccountType            string   `json:"bank_account_type"`
	Currency                   string   `json:"currency"`
	AccountNumber              string   `json:"account_number"`
	RoutingCodeType1           string   `json:"routing_code_type_1"`
	RoutingCodeValue1          string   `json:"routing_code_value_1"`
	RoutingCodeType2           string   `json:"routing_code_type_2"`
	RoutingCodeValue2          string   `json:"routing_code_value_2"`
	BicSwift                   string   `json:"bic_swift"`
	IBAN                       string   `json:"iban"`
	CreatedAt                  string   `json:"created_at"`
	UpdatedAt                  string   `json:"updated_at"`
}

// List is a paginated collection of beneficiaries.
type List struct {
	Beneficiaries []Beneficiary `json:"beneficiaries"`
	Pagination    interface{}   `json:"pagination"`
}

// CreateParams holds data for creating or validating a beneficiary.
type CreateParams struct {
	BankAccountHolderName      string   `form:"bank_account_holder_name"`
	BankCountry                string   `form:"bank_country"`
	Currency                   string   `form:"currency"`
	PaymentTypes               []string `form:"-"`
	BeneficiaryEntityType      string   `form:"beneficiary_entity_type,omitempty"`
	BeneficiaryCompanyName     string   `form:"beneficiary_company_name,omitempty"`
	BeneficiaryFirstName       string   `form:"beneficiary_first_name,omitempty"`
	BeneficiaryLastName        string   `form:"beneficiary_last_name,omitempty"`
	BeneficiaryCity            string   `form:"beneficiary_city,omitempty"`
	BeneficiaryPostcode        string   `form:"beneficiary_postcode,omitempty"`
	BeneficiaryStateOrProvince string   `form:"beneficiary_state_or_province,omitempty"`
	BeneficiaryCountry         string   `form:"beneficiary_country,omitempty"`
	BeneficiaryDateOfBirth     string   `form:"beneficiary_date_of_birth,omitempty"`
	BeneficiaryAddress         []string `form:"-"`
	AccountNumber              string   `form:"account_number,omitempty"`
	RoutingCodeType1           string   `form:"routing_code_type_1,omitempty"`
	RoutingCodeValue1          string   `form:"routing_code_value_1,omitempty"`
	RoutingCodeType2           string   `form:"routing_code_type_2,omitempty"`
	RoutingCodeValue2          string   `form:"routing_code_value_2,omitempty"`
	BicSwift                   string   `form:"bic_swift,omitempty"`
	IBAN                       string   `form:"iban,omitempty"`
	BankName                   string   `form:"bank_name,omitempty"`
	BankAccountType            string   `form:"bank_account_type,omitempty"`
	Name                       string   `form:"name,omitempty"`
	Email                      string   `form:"email,omitempty"`
}

// FilterParams are the search criteria accepted by Find.
type FilterParams struct {
	BankAccountHolderName string `form:"bank_account_holder_name,omitempty"`
	BeneficiaryCountry    string `form:"beneficiary_country,omitempty"`
	Currency              string `form:"currency,omitempty"`
	AccountNumber         string `form:"account_number,omitempty"`
	RoutingCode           string `form:"routing_code,omitempty"`
	BicSwift              string `form:"bic_swift,omitempty"`
	IBAN                  string `form:"iban,omitempty"`
	Name                  string `form:"name,omitempty"`
	BankName              string `form:"bank_name,omitempty"`
	Scope                 string `form:"scope,omitempty"`
	Page                  string `form:"page,omitempty"`
	PerPage               string `form:"per_page,omitempty"`
	Order                 string `form:"order,omitempty"`
	OrderAscDesc          string `form:"order_asc_desc,omitempty"`
}

// VerifyParams holds data for Confirmation of Payee (CoP/VoP).
type VerifyParams struct {
	BankAccountHolderName string   `form:"bank_account_holder_name"`
	AccountNumber         string   `form:"account_number,omitempty"`
	IBAN                  string   `form:"iban,omitempty"`
	RoutingCodeType1      string   `form:"routing_code_type_1,omitempty"`
	RoutingCodeValue1     string   `form:"routing_code_value_1,omitempty"`
	BankCountry           string   `form:"bank_country"`
	Currency              string   `form:"currency"`
	PaymentTypes          []string `form:"-"`
}

// VerifyResult is the CoP verification outcome.
type VerifyResult struct {
	Result      string `json:"result"`
	AccountName string `json:"account_name"`
	Type        string `json:"type"`
}

// Repository defines the port that infrastructure must satisfy.
type Repository interface {
	Create(ctx context.Context, p CreateParams) (*Beneficiary, error)
	Get(ctx context.Context, id string) (*Beneficiary, error)
	Update(ctx context.Context, id string, params map[string]string) (*Beneficiary, error)
	Find(ctx context.Context, p FilterParams) (*List, error)
	Delete(ctx context.Context, id string) (*Beneficiary, error)
	Validate(ctx context.Context, p CreateParams) (*Beneficiary, error)
	VerifyAccount(ctx context.Context, p VerifyParams) (*VerifyResult, error)
}
