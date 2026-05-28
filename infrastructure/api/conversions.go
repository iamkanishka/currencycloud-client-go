package api

import (
	"context"
	"net/url"

	"github.com/iamkanishka/currencycloud-client-go/domain/conversion"
	httpinfra "github.com/iamkanishka/currencycloud-client-go/infrastructure/http"
)

// ConversionAdapter implements conversion.Repository.
type ConversionAdapter struct{ base }

// NewConversionAdapter constructs a ConversionAdapter.
func NewConversionAdapter(b base) *ConversionAdapter { return &ConversionAdapter{b} }

var _ conversion.Repository = (*ConversionAdapter)(nil)

// Create books a new FX conversion.
func (a *ConversionAdapter) Create(ctx context.Context, p conversion.CreateParams) (*conversion.Conversion, error) {
	var out conversion.Conversion
	return &out, a.post(ctx, "/v2/conversions/create", httpinfra.StructToValues(p), &out)
}

// Get retrieves a conversion by UUID.
func (a *ConversionAdapter) Get(ctx context.Context, id string) (*conversion.Conversion, error) {
	var out conversion.Conversion
	return &out, a.get(ctx, "/v2/conversions/"+id, nil, &out)
}

// Find searches conversions with filter criteria.
func (a *ConversionAdapter) Find(ctx context.Context, p conversion.FilterParams) (*conversion.List, error) {
	var out conversion.List
	return &out, a.post(ctx, "/v2/conversions/find", httpinfra.StructToValues(p), &out)
}

// QuoteCancel returns a cancellation cost quote for a conversion.
func (a *ConversionAdapter) QuoteCancel(ctx context.Context, id string) (map[string]interface{}, error) {
	var out map[string]interface{}
	return out, a.get(ctx, "/v2/conversions/"+id+"/cancellation_quote", nil, &out)
}

// Cancel cancels a conversion.
func (a *ConversionAdapter) Cancel(ctx context.Context, id string) (*conversion.Conversion, error) {
	var out conversion.Conversion
	return &out, a.post(ctx, "/v2/conversions/"+id+"/cancel", url.Values{}, &out)
}

// QuoteDateChange returns a quote for changing the value date.
func (a *ConversionAdapter) QuoteDateChange(ctx context.Context, id, nd string) (map[string]interface{}, error) {
	var out map[string]interface{}
	return out, a.get(ctx, "/v2/conversions/"+id+"/date_change_quote",
		url.Values{"new_settlement_date": {nd}}, &out)
}

// DateChange executes a value-date change on a conversion.
func (a *ConversionAdapter) DateChange(ctx context.Context, id, nd string) (map[string]interface{}, error) {
	var out map[string]interface{}
	return out, a.post(ctx, "/v2/conversions/"+id+"/date_change",
		url.Values{"new_settlement_date": {nd}}, &out)
}

// SplitPreview previews splitting a conversion into parent and child.
func (a *ConversionAdapter) SplitPreview(ctx context.Context, id, amount string) (*conversion.Split, error) {
	var out conversion.Split
	return &out, a.get(ctx, "/v2/conversions/"+id+"/split_preview",
		url.Values{"amount": {amount}}, &out)
}

// Split executes a split on a conversion.
func (a *ConversionAdapter) Split(ctx context.Context, id, amount string) (*conversion.Split, error) {
	var out conversion.Split
	return &out, a.post(ctx, "/v2/conversions/"+id+"/split",
		url.Values{"amount": {amount}}, &out)
}

// SplitHistory returns the split history for a conversion.
func (a *ConversionAdapter) SplitHistory(ctx context.Context, id string) (map[string]interface{}, error) {
	var out map[string]interface{}
	return out, a.get(ctx, "/v2/conversions/"+id+"/split_history", nil, &out)
}

// ProfitAndLoss returns profit and loss data for conversions.
func (a *ConversionAdapter) ProfitAndLoss(ctx context.Context, p conversion.ProfitAndLossParams) (*conversion.ProfitAndLossList, error) {
	var out conversion.ProfitAndLossList
	return &out, a.get(ctx, "/v2/conversions/profit_and_loss", httpinfra.StructToValues(p), &out)
}
