// Package payment defines the Payment bounded context — outbound payments.
package payment

import "context"

// Payment is the root aggregate for an outbound payment.
type Payment struct {
	ID                         string `json:"id"`
	Amount                     string `json:"amount"`
	BeneficiaryID              string `json:"beneficiary_id"`
	Currency                   string `json:"currency"`
	Reference                  string `json:"reference"`
	Reason                     string `json:"reason"`
	Status                     string `json:"status"`
	PaymentType                string `json:"payment_type"`
	PaymentDate                string `json:"payment_date"`
	TransferredAt              string `json:"transferred_at"`
	AuthorisationStepsRequired int    `json:"authorisation_steps_required"` //nolint:misspell
	CreatorContactID           string `json:"creator_contact_id"`
	LastUpdaterContactID       string `json:"last_updater_contact_id"`
	ShortReference             string `json:"short_reference"`
	ConversionID               string `json:"conversion_id"`
	FailureReason              string `json:"failure_reason"`
	PaymentGroupID             string `json:"payment_group_id"`
	UniqueRequestID            string `json:"unique_request_id"`
	FeeAmount                  string `json:"fee_amount"`
	FeeCurrency                string `json:"fee_currency"`
	FailureReturnedAmount      string `json:"failure_returned_amount"`
	CreatedAt                  string `json:"created_at"`
	UpdatedAt                  string `json:"updated_at"`
}

// List is a paginated collection of payments.
type List struct {
	Payments   []Payment   `json:"payments"`
	Pagination interface{} `json:"pagination"`
}

// SCAInfo carries Strong Customer Authentication metadata from Validate.
type SCAInfo struct {
	Required bool   `json:"required"`
	ID       string `json:"id"`
	Type     string `json:"type"`
}

// ValidateResult is returned by Validate. Check SCA.Required before Create.
type ValidateResult struct {
	ID  string  `json:"id"`
	SCA SCAInfo `json:"sca"`
}

// Confirmation is the settlement confirmation for a completed payment.
type Confirmation struct {
	ID              string `json:"id"`
	PaymentID       string `json:"payment_id"`
	AccountID       string `json:"account_id"`
	ShortReference  string `json:"short_reference"`
	Currency        string `json:"currency"`
	Amount          string `json:"amount"`
	Status          string `json:"status"`
	ConfirmationURL string `json:"confirmation_url"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}

// Submission holds raw SWIFT MT103/pacs.008 data for priority payments.
type Submission struct {
	PaymentID     string `json:"payment_id"`
	SubmissionRef string `json:"submission_ref"`
	Status        string `json:"status"`
	MT103         string `json:"mt103"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}

// Tracking holds live tracking information through the correspondent network.
type Tracking struct {
	UETR              string                   `json:"uetr"`
	PaymentID         string                   `json:"payment_id"`
	InitiationTime    string                   `json:"initiation_time"`
	CompletionTime    string                   `json:"completion_time"`
	LastUpdateTime    string                   `json:"last_update_time"`
	TransactionStatus map[string]interface{}   `json:"transaction_status"`
	Events            []map[string]interface{} `json:"payment_events"`
}

// DeliveryDate is the response from GetDeliveryDate.
type DeliveryDate struct {
	PaymentDeliveryDate string `json:"payment_delivery_date"`
	PaymentCutoffTime   string `json:"payment_cutoff_time"`
}

// CreateParams holds data for creating or validating a payment.
type CreateParams struct {
	Currency                 string `form:"currency"`
	BeneficiaryID            string `form:"beneficiary_id"`
	Amount                   string `form:"amount"`
	Reason                   string `form:"reason"`
	Reference                string `form:"reference"`
	PaymentDate              string `form:"payment_date,omitempty"`
	PaymentType              string `form:"payment_type,omitempty"`
	ConversionID             string `form:"conversion_id,omitempty"`
	PayerEntityType          string `form:"payer_entity_type,omitempty"`
	PayerCompanyName         string `form:"payer_company_name,omitempty"`
	PayerFirstName           string `form:"payer_first_name,omitempty"`
	PayerLastName            string `form:"payer_last_name,omitempty"`
	PayerCity                string `form:"payer_city,omitempty"`
	PayerCountry             string `form:"payer_country,omitempty"`
	PayerDateOfBirth         string `form:"payer_date_of_birth,omitempty"`
	PayerIdentificationType  string `form:"payer_identification_type,omitempty"`
	PayerIdentificationValue string `form:"payer_identification_value,omitempty"`
	UniqueRequestID          string `form:"unique_request_id,omitempty"`
	PurposeCode              string `form:"purpose_code,omitempty"`
	ChargeType               string `form:"charge_type,omitempty"`
	FeeAmount                string `form:"fee_amount,omitempty"`
	FeeCurrency              string `form:"fee_currency,omitempty"`
	SCAToken                 string `form:"sca_token,omitempty"`
	SCAID                    string `form:"sca_id,omitempty"`
}

// FilterParams are the search criteria accepted by Find.
type FilterParams struct {
	ShortReference  string `form:"short_reference,omitempty"`
	Currency        string `form:"currency,omitempty"`
	AmountFrom      string `form:"amount_from,omitempty"`
	AmountTo        string `form:"amount_to,omitempty"`
	Status          string `form:"status,omitempty"`
	Reason          string `form:"reason,omitempty"`
	PaymentDateFrom string `form:"payment_date_from,omitempty"`
	PaymentDateTo   string `form:"payment_date_to,omitempty"`
	CreatedAtFrom   string `form:"created_at_from,omitempty"`
	CreatedAtTo     string `form:"created_at_to,omitempty"`
	BeneficiaryID   string `form:"beneficiary_id,omitempty"`
	ConversionID    string `form:"conversion_id,omitempty"`
	UniqueRequestID string `form:"unique_request_id,omitempty"`
	Scope           string `form:"scope,omitempty"`
	Page            string `form:"page,omitempty"`
	PerPage         string `form:"per_page,omitempty"`
	Order           string `form:"order,omitempty"`
	OrderAscDesc    string `form:"order_asc_desc,omitempty"`
}

// DeliveryDateParams holds parameters for GetDeliveryDate.
type DeliveryDateParams struct {
	PaymentDate string `form:"payment_date"`
	PaymentType string `form:"payment_type"`
	Currency    string `form:"currency"`
	BankCountry string `form:"bank_country"`
}

// Repository defines the port that infrastructure must satisfy.
type Repository interface {
	Create(ctx context.Context, p CreateParams) (*Payment, error)
	Get(ctx context.Context, id string) (*Payment, error)
	Find(ctx context.Context, p FilterParams) (*List, error)
	Update(ctx context.Context, id string, params map[string]string) (*Payment, error)
	Delete(ctx context.Context, id string) (*Payment, error)
	Validate(ctx context.Context, p CreateParams) (*ValidateResult, error)
	Authorise(ctx context.Context, paymentIDs []string) (map[string]interface{}, error) //nolint:misspell
	GetConfirmation(ctx context.Context, id string) (*Confirmation, error)
	GetSubmission(ctx context.Context, id string) (*Submission, error)
	GetTracking(ctx context.Context, id string) (*Tracking, error)
	GetDeliveryDate(ctx context.Context, p DeliveryDateParams) (*DeliveryDate, error)
	QuoteFee(ctx context.Context, params map[string]string) (map[string]interface{}, error)
	GetFeeRules(ctx context.Context, params map[string]string) (map[string]interface{}, error)
	AssignFeeRule(ctx context.Context, params map[string]string) (map[string]interface{}, error)
	UnassignFeeRule(ctx context.Context, params map[string]string) (map[string]interface{}, error)
	ResendNotification(ctx context.Context, id string) (map[string]interface{}, error)
}
