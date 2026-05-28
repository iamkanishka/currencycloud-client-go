package testhelper

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

type Server struct {
	*httptest.Server
	Mux       *http.ServeMux
	AuthCalls *int
}

func New(t *testing.T) *Server {
	t.Helper()
	mux := http.NewServeMux()
	n := 0
	mux.HandleFunc("/v2/authenticate/api", func(w http.ResponseWriter, r *http.Request) {
		n++
		writeJSON(w, 200, map[string]string{"auth_token": "test-token-abc123"})
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return &Server{Server: srv, Mux: mux, AuthCalls: &n}
}
func (s *Server) Handle(method, path string, status int, body interface{}) {
	s.Mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			http.Error(w, "wrong method: "+r.Method, http.StatusMethodNotAllowed)
			return
		}
		writeJSON(w, status, body)
	})
}
func (s *Server) HandleFunc(path string, fn http.HandlerFunc) { s.Mux.HandleFunc(path, fn) }
func writeJSON(w http.ResponseWriter, status int, body interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		http.Error(w, "encode error: "+err.Error(), http.StatusInternalServerError)
	}
}
func AccountFixture(overrides ...map[string]interface{}) map[string]interface{} {
	f := map[string]interface{}{
		"id": "acct-test-001", "legal_entity_type": "company", "account_name": "Test Company Ltd",
		"status": "enabled", "country": "GB", "spread_table": "fxo_master_spread_0",
		"short_reference": "200101-XXXXX", "api_trading": true, "online_trading": true,
		"phone_trading": false, "process_third_party_funds": false, "settlement_type": "net",
		"created_at": "2024-01-01T00:00:00+00:00", "updated_at": "2024-01-01T00:00:00+00:00",
	}
	for _, o := range overrides {
		for k, v := range o {
			f[k] = v
		}
	}
	return f
}
func BalanceFixture(currency string, overrides ...map[string]interface{}) map[string]interface{} {
	f := map[string]interface{}{
		"id": "bal-" + currency + "-test", "account_id": "acct-test-001",
		"currency": currency, "amount": "10000.00",
		"created_at": "2024-01-01T00:00:00+00:00", "updated_at": "2024-01-01T00:00:00+00:00",
	}
	for _, o := range overrides {
		for k, v := range o {
			f[k] = v
		}
	}
	return f
}
func ConversionFixture(overrides ...map[string]interface{}) map[string]interface{} {
	f := map[string]interface{}{
		"id": "conv-test-001", "account_id": "acct-test-001", "creator_contact_id": "contact-test-001",
		"short_reference": "20240101-XXXXX", "settlement_date": "2024-01-03T14:00:00+00:00",
		"conversion_date": "2024-01-03", "status": "awaiting_funds", "currency_pair": "GBPEUR",
		"buy_currency": "EUR", "sell_currency": "GBP", "fixed_side": "buy",
		"client_buy_amount": "10000.00", "client_sell_amount": "8621.55", "client_rate": "1.1590",
		"mid_market_rate": "1.1600", "deposit_required": false, "deposit_amount": "0.00",
		"deposit_currency": "GBP", "deposit_status": "not_required", "payment_ids": []interface{}{},
		"created_at": "2024-01-01T00:00:00+00:00", "updated_at": "2024-01-01T00:00:00+00:00",
	}
	for _, o := range overrides {
		for k, v := range o {
			f[k] = v
		}
	}
	return f
}
func BeneficiaryFixture(overrides ...map[string]interface{}) map[string]interface{} {
	f := map[string]interface{}{
		"id": "bene-test-001", "bank_account_holder_name": "ACME GmbH", "name": "ACME GmbH",
		"payment_types": []interface{}{"regular"}, "beneficiary_address": []interface{}{"Unter den Linden 1"},
		"beneficiary_country": "DE", "beneficiary_entity_type": "company",
		"bank_country": "DE", "bank_name": "Commerzbank", "currency": "EUR",
		"iban": "DE89370400440532013000", "bic_swift": "COBADEFFXXX",
		"created_at": "2024-01-01T00:00:00+00:00", "updated_at": "2024-01-01T00:00:00+00:00",
	}
	for _, o := range overrides {
		for k, v := range o {
			f[k] = v
		}
	}
	return f
}
func PaymentFixture(overrides ...map[string]interface{}) map[string]interface{} {
	f := map[string]interface{}{
		"id": "pay-test-001", "amount": "10000.00", "beneficiary_id": "bene-test-001",
		"currency": "EUR", "reference": "INV-001", "reason": "Invoice payment",
		"status": "ready_to_send", "payment_type": "regular", "payment_date": "2024-01-03",
		"authorisation_steps_required": 0, "creator_contact_id": "contact-test-001",
		"last_updater_contact_id": "contact-test-001", "short_reference": "20240101-YYYYY",
		"failure_reason": "", "failure_returned_amount": "0.00",
		"created_at": "2024-01-01T00:00:00+00:00", "updated_at": "2024-01-01T00:00:00+00:00",
	}
	for _, o := range overrides {
		for k, v := range o {
			f[k] = v
		}
	}
	return f
}
func TransferFixture(overrides ...map[string]interface{}) map[string]interface{} {
	f := map[string]interface{}{
		"id": "tx-test-001", "short_reference": "20240101-TTTTT",
		"source_account_id": "acct-src-001", "destination_account_id": "acct-dst-001",
		"currency": "EUR", "amount": "5000.00", "status": "completed",
		"created_at": "2024-01-01T00:00:00+00:00", "updated_at": "2024-01-01T00:00:00+00:00",
	}
	for _, o := range overrides {
		for k, v := range o {
			f[k] = v
		}
	}
	return f
}
func RateFixture(overrides ...map[string]interface{}) map[string]interface{} {
	f := map[string]interface{}{
		"settlement_cut_off_time": "2024-01-03T14:30:00+00:00", "currency_pair": "GBPEUR",
		"client_buy_currency": "EUR", "client_sell_currency": "GBP",
		"client_buy_amount": "10000.00", "client_sell_amount": "8621.55",
		"fixed_side": "buy", "client_rate": "1.1590", "mid_market_rate": "1.1600",
		"deposit_required": false, "deposit_amount": "0.00", "deposit_currency": "GBP",
	}
	for _, o := range overrides {
		for k, v := range o {
			f[k] = v
		}
	}
	return f
}
func TransactionFixture(overrides ...map[string]interface{}) map[string]interface{} {
	f := map[string]interface{}{
		"id": "txn-test-001", "account_id": "acct-test-001", "currency": "EUR",
		"amount": "10000.00", "balance_amount": "25000.00", "type": "credit",
		"related_entity_type": "conversion", "status": "completed", "action": "conversion",
		"created_at": "2024-01-01T00:00:00+00:00", "updated_at": "2024-01-01T00:00:00+00:00",
	}
	for _, o := range overrides {
		for k, v := range o {
			f[k] = v
		}
	}
	return f
}
func PaginationFixture(total int) map[string]interface{} {
	return map[string]interface{}{
		"total_entries": total, "total_pages": 1, "current_page": 1, "per_page": 25,
		"previous_page": -1, "next_page": -1, "order": "created_at", "order_asc_desc": "asc",
	}
}
func APIErrorBody(errorCode, field, code, message string) map[string]interface{} {
	return map[string]interface{}{
		"error_code": errorCode,
		"error_messages": map[string]interface{}{
			field: []interface{}{map[string]interface{}{"code": code, "message": message, "params": map[string]interface{}{}}},
		},
	}
}
