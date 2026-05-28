package api

import (
	"context"

	"github.com/iamkanishka/currencycloud-client-go/domain/rate"
	httpinfra "github.com/iamkanishka/currencycloud-client-go/infrastructure/http"
)

// RateAdapter implements rate.Repository.
type RateAdapter struct{ base }

// NewRateAdapter constructs a RateAdapter.
func NewRateAdapter(b base) *RateAdapter { return &RateAdapter{b} }

var _ rate.Repository = (*RateAdapter)(nil)

// GetBasic returns indicative (non-tradeable) rates for one or more currency pairs.
func (a *RateAdapter) GetBasic(ctx context.Context, p rate.BasicParams) (*rate.BasicRates, error) {
	var out rate.BasicRates
	return &out, a.get(ctx, "/v2/rates/find", httpinfra.StructToValues(p), &out)
}

// GetDetailed returns a firm rate quote for a single currency pair.
func (a *RateAdapter) GetDetailed(ctx context.Context, p rate.DetailedParams) (*rate.DetailedRate, error) {
	var out rate.DetailedRate
	return &out, a.get(ctx, "/v2/rates/detailed", httpinfra.StructToValues(p), &out)
}
