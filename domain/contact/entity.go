// Package contact defines the Contact bounded context.
package contact

import "context"

// Contact is the root aggregate — a person associated with an account.
type Contact struct {
	ID                           string   `json:"id"`
	AccountID                    string   `json:"account_id"`
	FirstName                    string   `json:"first_name"`
	LastName                     string   `json:"last_name"`
	EmailAddress                 string   `json:"email_address"`
	PhoneNumber                  string   `json:"phone_number"`
	Status                       string   `json:"status"`
	Locale                       string   `json:"locale"`
	Timezone                     string   `json:"timezone"`
	DateOfBirth                  string   `json:"date_of_birth"`
	Country                      string   `json:"country"`
	BaseCurrency                 string   `json:"base_currency"`
	ExpectedCountriesOfOperation []string `json:"expected_countries_of_operation"`
	LoginID                      string   `json:"login_id"`
	CreatedAt                    string   `json:"created_at"`
	UpdatedAt                    string   `json:"updated_at"`
}

// List is a paginated collection of contacts.
type List struct {
	Contacts   []Contact   `json:"contacts"`
	Pagination interface{} `json:"pagination"`
}

// CreateParams holds data required to create a contact.
type CreateParams struct {
	AccountID                    string   `form:"account_id"`
	FirstName                    string   `form:"first_name"`
	LastName                     string   `form:"last_name"`
	EmailAddress                 string   `form:"email_address"`
	PhoneNumber                  string   `form:"phone_number"`
	Status                       string   `form:"status,omitempty"`
	Locale                       string   `form:"locale,omitempty"`
	Timezone                     string   `form:"timezone,omitempty"`
	DateOfBirth                  string   `form:"date_of_birth,omitempty"`
	Country                      string   `form:"country,omitempty"`
	BaseCurrency                 string   `form:"base_currency,omitempty"`
	ExpectedCountriesOfOperation []string `form:"-"`
}

// FilterParams are the search criteria accepted by Find.
type FilterParams struct {
	AccountID    string `form:"account_id,omitempty"`
	FirstName    string `form:"first_name,omitempty"`
	LastName     string `form:"last_name,omitempty"`
	EmailAddress string `form:"email_address,omitempty"`
	Status       string `form:"status,omitempty"`
	Page         string `form:"page,omitempty"`
	PerPage      string `form:"per_page,omitempty"`
}

// HMACKeyResult is returned by GenerateHMACKey.
type HMACKeyResult struct {
	HMACKey string `json:"hmac_key"`
}

// Repository defines the port that infrastructure must satisfy.
type Repository interface {
	Create(ctx context.Context, p CreateParams) (*Contact, error)
	Get(ctx context.Context, id string) (*Contact, error)
	Update(ctx context.Context, id string, params map[string]string) (*Contact, error)
	Find(ctx context.Context, p FilterParams) (*List, error)
	Current(ctx context.Context) (*Contact, error)
	GenerateHMACKey(ctx context.Context, id string) (*HMACKeyResult, error)
}
