package api

import (
	"context"
	"net/url"

	"github.com/iamkanishka/currencycloud-client-go/domain/beneficiary"
	httpinfra "github.com/iamkanishka/currencycloud-client-go/infrastructure/http"
)

// BeneficiaryAdapter implements beneficiary.Repository.
type BeneficiaryAdapter struct{ base }

// NewBeneficiaryAdapter constructs a BeneficiaryAdapter.
func NewBeneficiaryAdapter(b base) *BeneficiaryAdapter { return &BeneficiaryAdapter{b} }

var _ beneficiary.Repository = (*BeneficiaryAdapter)(nil)

func encodeCreateParams(p beneficiary.CreateParams) url.Values {
	params := httpinfra.StructToValues(p)
	for _, pt := range p.PaymentTypes {
		params.Add("payment_types[]", pt)
	}
	for _, addr := range p.BeneficiaryAddress {
		params.Add("beneficiary_address[]", addr)
	}
	return params
}

// Create creates a new beneficiary.
func (a *BeneficiaryAdapter) Create(ctx context.Context, p beneficiary.CreateParams) (*beneficiary.Beneficiary, error) {
	var out beneficiary.Beneficiary
	return &out, a.post(ctx, "/v2/beneficiaries/create", encodeCreateParams(p), &out)
}

// Get retrieves a beneficiary by UUID.
func (a *BeneficiaryAdapter) Get(ctx context.Context, id string) (*beneficiary.Beneficiary, error) {
	var out beneficiary.Beneficiary
	return &out, a.get(ctx, "/v2/beneficiaries/"+id, nil, &out)
}

// Update updates a beneficiary.
func (a *BeneficiaryAdapter) Update(ctx context.Context, id string, params map[string]string) (*beneficiary.Beneficiary, error) {
	var out beneficiary.Beneficiary
	return &out, a.post(ctx, "/v2/beneficiaries/update/"+id, httpinfra.FromMap(params), &out)
}

// Find searches beneficiaries matching filter criteria.
func (a *BeneficiaryAdapter) Find(ctx context.Context, p beneficiary.FilterParams) (*beneficiary.List, error) {
	var out beneficiary.List
	return &out, a.post(ctx, "/v2/beneficiaries/find", httpinfra.StructToValues(p), &out)
}

// Delete permanently deletes a beneficiary.
func (a *BeneficiaryAdapter) Delete(ctx context.Context, id string) (*beneficiary.Beneficiary, error) {
	var out beneficiary.Beneficiary
	return &out, a.post(ctx, "/v2/beneficiaries/delete/"+id, url.Values{}, &out)
}

// Validate validates beneficiary details without saving.
func (a *BeneficiaryAdapter) Validate(ctx context.Context, p beneficiary.CreateParams) (*beneficiary.Beneficiary, error) {
	var out beneficiary.Beneficiary
	return &out, a.post(ctx, "/v2/beneficiaries/validate", encodeCreateParams(p), &out)
}

// VerifyAccount performs a Confirmation of Payee (CoP/VoP) check.
func (a *BeneficiaryAdapter) VerifyAccount(ctx context.Context, p beneficiary.VerifyParams) (*beneficiary.VerifyResult, error) {
	params := httpinfra.StructToValues(p)
	for _, pt := range p.PaymentTypes {
		params.Add("payment_types[]", pt)
	}
	var out beneficiary.VerifyResult
	return &out, a.post(ctx, "/v2/beneficiaries/account_verification", params, &out)
}
