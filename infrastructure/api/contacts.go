package api

import (
	"context"

	"github.com/iamkanishka/currencycloud-client-go/domain/contact"
	httpinfra "github.com/iamkanishka/currencycloud-client-go/infrastructure/http"
)

// ContactAdapter implements contact.Repository.
type ContactAdapter struct{ base }

// NewContactAdapter constructs a ContactAdapter.
func NewContactAdapter(b base) *ContactAdapter { return &ContactAdapter{b} }

var _ contact.Repository = (*ContactAdapter)(nil)

// Create creates a new contact.
func (a *ContactAdapter) Create(ctx context.Context, p contact.CreateParams) (*contact.Contact, error) {
	params := httpinfra.StructToValues(p)
	for _, c := range p.ExpectedCountriesOfOperation {
		params.Add("expected_countries_of_operation[]", c)
	}
	var out contact.Contact
	return &out, a.post(ctx, "/v2/contacts/create", params, &out)
}

// Get retrieves a contact by UUID.
func (a *ContactAdapter) Get(ctx context.Context, id string) (*contact.Contact, error) {
	var out contact.Contact
	return &out, a.get(ctx, "/v2/contacts/"+id, nil, &out)
}

// Update updates a contact.
func (a *ContactAdapter) Update(ctx context.Context, id string, params map[string]string) (*contact.Contact, error) {
	var out contact.Contact
	return &out, a.post(ctx, "/v2/contacts/update/"+id, httpinfra.FromMap(params), &out)
}

// Find searches contacts.
func (a *ContactAdapter) Find(ctx context.Context, p contact.FilterParams) (*contact.List, error) {
	var out contact.List
	return &out, a.post(ctx, "/v2/contacts/find", httpinfra.StructToValues(p), &out)
}

// Current returns the contact for the authenticated user.
func (a *ContactAdapter) Current(ctx context.Context) (*contact.Contact, error) {
	var out contact.Contact
	return &out, a.get(ctx, "/v2/contacts/current", nil, &out)
}

// GenerateHMACKey generates an HMAC key for webhook verification.
func (a *ContactAdapter) GenerateHMACKey(ctx context.Context, id string) (*contact.HMACKeyResult, error) {
	var out contact.HMACKeyResult
	return &out, a.post(ctx, "/v2/contacts/"+id+"/generate_hmac_key", nil, &out)
}
