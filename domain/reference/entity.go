// Package reference defines the Reference bounded context — static lookup data.
package reference

import "context"

// BeneficiaryRequiredDetailsParams filters the beneficiary required details endpoint.
type BeneficiaryRequiredDetailsParams struct {
	Currency              string `form:"currency,omitempty"`
	BankAccountCountry    string `form:"bank_account_country,omitempty"`
	BeneficiaryEntityType string `form:"beneficiary_entity_type,omitempty"`
}

// ConversionDatesParams holds parameters for GetConversionDates.
type ConversionDatesParams struct {
	ConversionPair string `form:"conversion_pair"`
	StartDate      string `form:"start_date,omitempty"`
}

// PaymentDatesParams holds parameters for GetPaymentDates.
type PaymentDatesParams struct {
	Currency  string `form:"currency"`
	StartDate string `form:"start_date,omitempty"`
}

// PayerRequiredDetailsParams holds parameters for GetPayerRequiredDetails.
type PayerRequiredDetailsParams struct {
	PayerCountry    string `form:"payer_country"`
	PayerEntityType string `form:"payer_entity_type,omitempty"`
	PaymentType     string `form:"payment_type,omitempty"`
}

// BankDetailsParams holds parameters for GetBankDetails.
type BankDetailsParams struct {
	IdentifierType  string `form:"identifier_type"`
	IdentifierValue string `form:"identifier_value"`
}

// Repository defines the port that infrastructure must satisfy.
type Repository interface {
	GetBeneficiaryRequiredDetails(ctx context.Context, p BeneficiaryRequiredDetailsParams) (map[string]interface{}, error)
	GetAvailableCurrencies(ctx context.Context) (map[string]interface{}, error)
	GetConversionDates(ctx context.Context, p ConversionDatesParams) (map[string]interface{}, error)
	GetPaymentDates(ctx context.Context, p PaymentDatesParams) (map[string]interface{}, error)
	GetSettlementAccounts(ctx context.Context, currency string) (map[string]interface{}, error)
	GetPayerRequiredDetails(ctx context.Context, p PayerRequiredDetailsParams) (map[string]interface{}, error)
	GetPaymentPurposeCodes(ctx context.Context, currency, bankAccountCountry string) (map[string]interface{}, error)
	GetBankDetails(ctx context.Context, p BankDetailsParams) (map[string]interface{}, error)
	GetPaymentFeeRules(ctx context.Context, params map[string]string) (map[string]interface{}, error)
}
