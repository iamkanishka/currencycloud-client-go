// Package rate defines the Rate bounded context — FX rate queries.
package rate

import "context"

// BasicRates holds indicative rates keyed by currency pair (e.g. "GBPEUR").
type BasicRates struct {
	Rates       map[string][]string `json:"rates"`
	Unavailable []string            `json:"unavailable"`
}

// DetailedRate is a firm, tradeable rate quote for a single currency pair.
type DetailedRate struct {
	SettlementCutOffTime string `json:"settlement_cut_off_time"`
	CurrencyPair         string `json:"currency_pair"`
	ClientBuyCurrency    string `json:"client_buy_currency"`
	ClientSellCurrency   string `json:"client_sell_currency"`
	ClientBuyAmount      string `json:"client_buy_amount"`
	ClientSellAmount     string `json:"client_sell_amount"`
	FixedSide            string `json:"fixed_side"`
	ClientRate           string `json:"client_rate"`
	PartnerRate          string `json:"partner_rate"`
	CoreRate             string `json:"core_rate"`
	DepositRequired      bool   `json:"deposit_required"`
	DepositAmount        string `json:"deposit_amount"`
	DepositCurrency      string `json:"deposit_currency"`
	MidMarketRate        string `json:"mid_market_rate"`
}

// BasicParams holds parameters for querying indicative rates.
type BasicParams struct {
	CurrencyPair       string `form:"currency_pair"`
	IgnoreInvalidPairs bool   `form:"ignore_invalid_pairs,omitempty"`
}

// DetailedParams holds parameters for querying a firm rate.
type DetailedParams struct {
	BuyCurrency    string `form:"buy_currency"`
	SellCurrency   string `form:"sell_currency"`
	FixedSide      string `form:"fixed_side"`
	Amount         string `form:"amount"`
	ConversionDate string `form:"conversion_date,omitempty"`
}

// Repository defines the port that infrastructure must satisfy.
type Repository interface {
	GetBasic(ctx context.Context, p BasicParams) (*BasicRates, error)
	GetDetailed(ctx context.Context, p DetailedParams) (*DetailedRate, error)
}
