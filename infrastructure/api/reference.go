package api

import (
	"context"
	"net/url"

	"github.com/iamkanishka/currencycloud-client-go/domain/reference"
	httpinfra "github.com/iamkanishka/currencycloud-client-go/infrastructure/http"
)

// ReferenceAdapter implements reference.Repository.
type ReferenceAdapter struct{ base }

// NewReferenceAdapter constructs a ReferenceAdapter.
func NewReferenceAdapter(b base) *ReferenceAdapter { return &ReferenceAdapter{b} }

var _ reference.Repository = (*ReferenceAdapter)(nil)

// GetBeneficiaryRequiredDetails returns required fields for a beneficiary corridor.
func (a *ReferenceAdapter) GetBeneficiaryRequiredDetails(
	ctx context.Context, p reference.BeneficiaryRequiredDetailsParams,
) (map[string]interface{}, error) {
	var out map[string]interface{}
	return out, a.get(ctx, "/v2/reference/beneficiary_required_details", httpinfra.StructToValues(p), &out)
}

// GetAvailableCurrencies returns all currencies supported on the platform.
func (a *ReferenceAdapter) GetAvailableCurrencies(ctx context.Context) (map[string]interface{}, error) {
	var out map[string]interface{}
	return out, a.get(ctx, "/v2/reference/currencies", nil, &out)
}

// GetConversionDates returns non-trading dates for a currency pair.
func (a *ReferenceAdapter) GetConversionDates(ctx context.Context, p reference.ConversionDatesParams) (map[string]interface{}, error) {
	var out map[string]interface{}
	return out, a.get(ctx, "/v2/reference/conversion_dates", httpinfra.StructToValues(p), &out)
}

// GetPaymentDates returns non-payment dates for a currency.
func (a *ReferenceAdapter) GetPaymentDates(ctx context.Context, p reference.PaymentDatesParams) (map[string]interface{}, error) {
	var out map[string]interface{}
	return out, a.get(ctx, "/v2/reference/payment_dates", httpinfra.StructToValues(p), &out)
}

// GetSettlementAccounts returns the SSIs (Standard Settlement Instructions).
func (a *ReferenceAdapter) GetSettlementAccounts(ctx context.Context, currency string) (map[string]interface{}, error) {
	params := url.Values{}
	if currency != "" {
		params.Set("currency", currency)
	}
	var out map[string]interface{}
	return out, a.get(ctx, "/v2/reference/settlement_accounts", params, &out)
}

// GetPayerRequiredDetails returns required payer fields for a payment corridor.
func (a *ReferenceAdapter) GetPayerRequiredDetails(
	ctx context.Context, p reference.PayerRequiredDetailsParams,
) (map[string]interface{}, error) {
	var out map[string]interface{}
	return out, a.get(ctx, "/v2/reference/payer_required_details", httpinfra.StructToValues(p), &out)
}

// GetPaymentPurposeCodes returns valid purpose codes for a currency.
func (a *ReferenceAdapter) GetPaymentPurposeCodes(
	ctx context.Context, currency, bankAccountCountry string,
) (map[string]interface{}, error) {
	params := url.Values{"currency": {currency}}
	if bankAccountCountry != "" {
		params.Set("bank_account_country", bankAccountCountry)
	}
	var out map[string]interface{}
	return out, a.get(ctx, "/v2/reference/payment_purpose_codes", params, &out)
}

// GetBankDetails looks up bank details by routing code, IBAN, or BIC/SWIFT.
func (a *ReferenceAdapter) GetBankDetails(ctx context.Context, p reference.BankDetailsParams) (map[string]interface{}, error) {
	var out map[string]interface{}
	return out, a.get(ctx, "/v2/reference/bank_details", httpinfra.StructToValues(p), &out)
}

// GetPaymentFeeRules returns the payment fee rules for the account.
func (a *ReferenceAdapter) GetPaymentFeeRules(ctx context.Context, params map[string]string) (map[string]interface{}, error) {
	var out map[string]interface{}
	return out, a.get(ctx, "/v2/reference/payment_fee_rules", httpinfra.FromMap(params), &out)
}
