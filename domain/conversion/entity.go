// Package conversion defines the Conversion bounded context — FX trade lifecycle.
package conversion

import "context"

// Conversion is the root aggregate representing a foreign exchange trade.
type Conversion struct {
	ID                string   `json:"id"`
	AccountID         string   `json:"account_id"`
	CreatorContactID  string   `json:"creator_contact_id"`
	ShortReference    string   `json:"short_reference"`
	SettlementDate    string   `json:"settlement_date"`
	ConversionDate    string   `json:"conversion_date"`
	Status            string   `json:"status"`
	PartnerStatus     string   `json:"partner_status"`
	CurrencyPair      string   `json:"currency_pair"`
	BuyCurrency       string   `json:"buy_currency"`
	SellCurrency      string   `json:"sell_currency"`
	FixedSide         string   `json:"fixed_side"`
	PartnerBuyAmount  string   `json:"partner_buy_amount"`
	PartnerSellAmount string   `json:"partner_sell_amount"`
	ClientBuyAmount   string   `json:"client_buy_amount"`
	ClientSellAmount  string   `json:"client_sell_amount"`
	MidMarketRate     string   `json:"mid_market_rate"`
	CoreRate          string   `json:"core_rate"`
	PartnerRate       string   `json:"partner_rate"`
	ClientRate        string   `json:"client_rate"`
	DepositRequired   bool     `json:"deposit_required"`
	DepositAmount     string   `json:"deposit_amount"`
	DepositCurrency   string   `json:"deposit_currency"`
	DepositStatus     string   `json:"deposit_status"`
	DepositRequiredAt string   `json:"deposit_required_at"`
	PaymentIDs        []string `json:"payment_ids"`
	CreatedAt         string   `json:"created_at"`
	UpdatedAt         string   `json:"updated_at"`
}

// Split represents the result of splitting a conversion into parent and child.
type Split struct {
	ParentConversion Conversion `json:"parent_conversion"`
	ChildConversion  Conversion `json:"child_conversion"`
}

// ProfitAndLoss represents a P&L record on a conversion action.
type ProfitAndLoss struct {
	AccountID     string `json:"account_id"`
	ContactID     string `json:"contact_id"`
	ConversionID  string `json:"conversion_id"`
	EventType     string `json:"event_type"`
	Amount        string `json:"amount"`
	Currency      string `json:"currency"`
	EventDateTime string `json:"event_date_time"`
}

// ProfitAndLossList is a paginated list of P&L records.
type ProfitAndLossList struct {
	ProfitAndLosses []ProfitAndLoss `json:"profit_and_losses"`
	Pagination      interface{}     `json:"pagination"`
}

// List is a paginated collection of conversions.
type List struct {
	Conversions []Conversion `json:"conversions"`
	Pagination  interface{}  `json:"pagination"`
}

// CreateParams holds data for booking a new conversion.
type CreateParams struct {
	BuyCurrency     string `form:"buy_currency"`
	SellCurrency    string `form:"sell_currency"`
	FixedSide       string `form:"fixed_side"`
	Amount          string `form:"amount"`
	TermAgreement   bool   `form:"term_agreement"`
	ConversionDate  string `form:"conversion_date,omitempty"`
	ClientRate      string `form:"client_rate,omitempty"`
	CurrencyPair    string `form:"currency_pair,omitempty"`
	Reason          string `form:"reason,omitempty"`
	UniqueRequestID string `form:"unique_request_id,omitempty"`
}

// FilterParams are the search criteria accepted by Find.
type FilterParams struct {
	ShortReference     string `form:"short_reference,omitempty"`
	Status             string `form:"status,omitempty"`
	BuyCurrency        string `form:"buy_currency,omitempty"`
	SellCurrency       string `form:"sell_currency,omitempty"`
	CurrencyPair       string `form:"currency_pair,omitempty"`
	ConversionDateFrom string `form:"conversion_date_from,omitempty"`
	ConversionDateTo   string `form:"conversion_date_to,omitempty"`
	CreatedAtFrom      string `form:"created_at_from,omitempty"`
	CreatedAtTo        string `form:"created_at_to,omitempty"`
	UniqueRequestID    string `form:"unique_request_id,omitempty"`
	Scope              string `form:"scope,omitempty"`
	Page               string `form:"page,omitempty"`
	PerPage            string `form:"per_page,omitempty"`
	Order              string `form:"order,omitempty"`
	OrderAscDesc       string `form:"order_asc_desc,omitempty"`
}

// ProfitAndLossParams filters the ProfitAndLoss endpoint.
type ProfitAndLossParams struct {
	ContactID     string `form:"contact_id,omitempty"`
	AccountID     string `form:"account_id,omitempty"`
	ConversionIDs string `form:"conversion_ids,omitempty"`
	StartDate     string `form:"start_date,omitempty"`
	EndDate       string `form:"end_date,omitempty"`
	Page          string `form:"page,omitempty"`
	PerPage       string `form:"per_page,omitempty"`
}

// Repository defines the port that infrastructure must satisfy.
type Repository interface {
	Create(ctx context.Context, p CreateParams) (*Conversion, error)
	Get(ctx context.Context, id string) (*Conversion, error)
	Find(ctx context.Context, p FilterParams) (*List, error)
	QuoteCancel(ctx context.Context, id string) (map[string]interface{}, error)
	Cancel(ctx context.Context, id string) (*Conversion, error)
	QuoteDateChange(ctx context.Context, id, newSettlementDate string) (map[string]interface{}, error)
	DateChange(ctx context.Context, id, newSettlementDate string) (map[string]interface{}, error)
	SplitPreview(ctx context.Context, id, amount string) (*Split, error)
	Split(ctx context.Context, id, amount string) (*Split, error)
	SplitHistory(ctx context.Context, id string) (map[string]interface{}, error)
	ProfitAndLoss(ctx context.Context, p ProfitAndLossParams) (*ProfitAndLossList, error)
}
