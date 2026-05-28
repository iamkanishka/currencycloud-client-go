package api

import "context"

// Payer holds sender details associated with a payment.
type Payer struct {
	ID                  string `json:"id"`
	LegalEntityType     string `json:"legal_entity_type"`
	CompanyName         string `json:"company_name"`
	FirstName           string `json:"first_name"`
	LastName            string `json:"last_name"`
	City                string `json:"city"`
	Country             string `json:"country"`
	DateOfBirth         string `json:"date_of_birth"`
	IdentificationType  string `json:"identification_type"`
	IdentificationValue string `json:"identification_value"`
	CreatedAt           string `json:"created_at"`
	UpdatedAt           string `json:"updated_at"`
}

// PayerAdapter retrieves payer records.
type PayerAdapter struct{ base }

// NewPayerAdapter constructs a PayerAdapter.
func NewPayerAdapter(b base) *PayerAdapter { return &PayerAdapter{b} }

// Get retrieves the payer record associated with a payment.
func (a *PayerAdapter) Get(ctx context.Context, id string) (*Payer, error) {
	var out Payer
	return &out, a.get(ctx, "/v2/payers/"+id, nil, &out)
}
