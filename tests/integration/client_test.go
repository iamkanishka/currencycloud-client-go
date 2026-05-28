package integration_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	cc "github.com/iamkanishka/currencycloud-client-go"
	"github.com/iamkanishka/currencycloud-client-go/domain/account"
	"github.com/iamkanishka/currencycloud-client-go/domain/beneficiary"
	"github.com/iamkanishka/currencycloud-client-go/domain/conversion"
	"github.com/iamkanishka/currencycloud-client-go/domain/payment"
	"github.com/iamkanishka/currencycloud-client-go/domain/rate"
	"github.com/iamkanishka/currencycloud-client-go/domain/shared"
	"github.com/iamkanishka/currencycloud-client-go/domain/transfer"
	"github.com/iamkanishka/currencycloud-client-go/internal/testhelper"
)

// currencyEUR is used frequently in tests; extracted to satisfy goconst.
const currencyEUR = "EUR"

func newClient(t *testing.T, srv *testhelper.Server) *cc.Client {
	t.Helper()
	c, err := cc.NewClient("test@example.com", "test-api-key",
		cc.WithBaseURL(srv.URL), cc.WithTimeout(5*time.Second), cc.WithMaxRetries(0))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c
}
func TestAuth_OnFirstCall(t *testing.T) {
	srv := testhelper.New(t)
	client := newClient(t, srv)
	srv.Handle(http.MethodGet, "/v2/balances/"+currencyEUR, 200, testhelper.BalanceFixture(currencyEUR))
	if _, err := client.Balances.Get(context.Background(), currencyEUR); err != nil {
		t.Fatal(err)
	}
	if *srv.AuthCalls != 1 {
		t.Errorf("expected 1 auth call, got %d", *srv.AuthCalls)
	}
}
func TestAuth_TokenReused(t *testing.T) {
	srv := testhelper.New(t)
	client := newClient(t, srv)
	srv.Handle(http.MethodGet, "/v2/balances/"+currencyEUR, 200, testhelper.BalanceFixture(currencyEUR))
	srv.Handle(http.MethodGet, "/v2/balances/GBP", 200, testhelper.BalanceFixture("GBP"))
	if _, err := client.Balances.Get(context.Background(), currencyEUR); err != nil {
		t.Fatal(err)
	}
	if _, err := client.Balances.Get(context.Background(), "GBP"); err != nil {
		t.Fatal(err)
	}
	if *srv.AuthCalls != 1 {
		t.Errorf("expected 1 auth call, got %d", *srv.AuthCalls)
	}
}
func TestAuth_Logout(t *testing.T) {
	srv := testhelper.New(t)
	client := newClient(t, srv)
	logoutCalled := false
	srv.HandleFunc("/v2/authenticate/close_session", func(w http.ResponseWriter, r *http.Request) { logoutCalled = true; w.WriteHeader(200) })
	srv.Handle(http.MethodGet, "/v2/balances/"+currencyEUR, 200, testhelper.BalanceFixture(currencyEUR))
	if _, err := client.Balances.Get(context.Background(), currencyEUR); err != nil {
		t.Fatal(err)
	}
	if err := client.Logout(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !logoutCalled {
		t.Error("expected logout endpoint to be called")
	}
}
func TestOnBehalfOf_InjectsParam(t *testing.T) {
	const contactID = "ce404ead-1234-5678-abcd-ef0123456789"
	srv := testhelper.New(t)
	client := newClient(t, srv)
	var gotOBO string
	srv.HandleFunc("/v2/balances/"+currencyEUR, func(w http.ResponseWriter, r *http.Request) {
		gotOBO = r.URL.Query().Get("on_behalf_of")
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(testhelper.BalanceFixture(currencyEUR)); err != nil {
			http.Error(w, err.Error(), 500)
		}
	})
	if _, err := client.OnBehalfOf(contactID).Balances.Get(context.Background(), currencyEUR); err != nil {
		t.Fatal(err)
	}
	if gotOBO != contactID {
		t.Errorf("expected on_behalf_of=%s, got %q", contactID, gotOBO)
	}
}
func TestOnBehalfOf_DoesNotMutateParent(t *testing.T) {
	srv := testhelper.New(t)
	client := newClient(t, srv)
	sub := client.OnBehalfOf("uuid")
	if client.Balances == sub.Balances {
		t.Error("OnBehalfOf must return a new client")
	}
}
func TestBalances_Get(t *testing.T) {
	srv := testhelper.New(t)
	client := newClient(t, srv)
	srv.Handle(http.MethodGet, "/v2/balances/"+currencyEUR, 200, testhelper.BalanceFixture(currencyEUR))
	bal, err := client.Balances.Get(context.Background(), currencyEUR)
	if err != nil {
		t.Fatal(err)
	}
	if bal.Currency != currencyEUR {
		t.Errorf("expected EUR, got %s", bal.Currency)
	}
	if bal.Amount != "10000.00" {
		t.Errorf("expected 10000.00, got %s", bal.Amount)
	}
}
func TestBalances_Get_401(t *testing.T) {
	srv := testhelper.New(t)
	client := newClient(t, srv)
	srv.Handle(http.MethodGet, "/v2/balances/"+currencyEUR, 401,
		testhelper.APIErrorBody(
			"auth_failed", "base", "authentication_failed", "Bad credentials"))
	_, err := client.Balances.Get(context.Background(), currencyEUR)
	var authErr *shared.AuthenticationError
	if !errors.As(err, &authErr) {
		t.Errorf("expected *AuthenticationError, got %T: %v", err, err)
	}
}
func TestBalances_Get_429(t *testing.T) {
	srv := testhelper.New(t)
	client := newClient(t, srv)
	srv.HandleFunc("/v2/balances/"+currencyEUR, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "45")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(429)
		if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
			http.Error(w, err.Error(), 500)
		}
	})
	_, err := client.Balances.Get(context.Background(), currencyEUR)
	var rateErr *shared.TooManyRequestsError
	if !errors.As(err, &rateErr) {
		t.Fatalf("expected *TooManyRequestsError, got %T", err)
	}
	if rateErr.RetryAfter != 45 {
		t.Errorf("expected RetryAfter=45, got %d", rateErr.RetryAfter)
	}
}
func TestBalances_Find(t *testing.T) {
	srv := testhelper.New(t)
	client := newClient(t, srv)
	srv.Handle(http.MethodGet, "/v2/balances/find", 200, map[string]interface{}{
		"balances":   []interface{}{testhelper.BalanceFixture(currencyEUR), testhelper.BalanceFixture("GBP")},
		"pagination": testhelper.PaginationFixture(2),
	})
	result, err := client.Balances.Find(context.Background(), cc.FindBalancesParams{})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Balances) != 2 {
		t.Errorf("expected 2 balances, got %d", len(result.Balances))
	}
}
func TestAccounts_Create(t *testing.T) {
	srv := testhelper.New(t)
	client := newClient(t, srv)
	srv.HandleFunc("/v2/accounts/create", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		if r.FormValue("account_name") == "" {
			w.WriteHeader(400)
			if err := json.NewEncoder(w).Encode(testhelper.APIErrorBody("bad_request", "account_name", "required", "Required")); err != nil {
				t.Logf("encode error body: %v", err)
			}
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(testhelper.AccountFixture()); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	acct, err := client.Accounts.Create(context.Background(), account.CreateParams{
		AccountName: "Test Company Ltd", LegalEntityType: "company"})
	if err != nil {
		t.Fatal(err)
	}
	if acct.AccountName != "Test Company Ltd" {
		t.Errorf("got %s", acct.AccountName)
	}
}
func TestAccounts_Current(t *testing.T) {
	srv := testhelper.New(t)
	client := newClient(t, srv)
	srv.Handle(http.MethodGet, "/v2/accounts/current", 200, testhelper.AccountFixture())
	acct, err := client.Accounts.Current(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if acct.Status != "enabled" {
		t.Errorf("expected enabled, got %s", acct.Status)
	}
}
func TestRates_GetDetailed(t *testing.T) {
	srv := testhelper.New(t)
	client := newClient(t, srv)
	srv.Handle(http.MethodGet, "/v2/rates/detailed", 200, testhelper.RateFixture())
	r, err := client.Rates.GetDetailed(context.Background(), rate.DetailedParams{
		BuyCurrency: currencyEUR, SellCurrency: "GBP",
		FixedSide: "buy", Amount: "10000.00"})
	if err != nil {
		t.Fatal(err)
	}
	if r.ClientRate != "1.1590" {
		t.Errorf("expected 1.1590, got %s", r.ClientRate)
	}
}
func TestRates_GetBasic(t *testing.T) {
	srv := testhelper.New(t)
	client := newClient(t, srv)
	ratesBody := map[string]interface{}{
		"rates":       map[string]interface{}{"GBPEUR": []string{"1.1590", "1.1600"}},
		"unavailable": []interface{}{},
	}
	srv.Handle(http.MethodGet, "/v2/rates/find", 200, ratesBody)
	result, err := client.Rates.GetBasic(context.Background(), rate.BasicParams{CurrencyPair: "GBPEUR"})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := result.Rates["GBPEUR"]; !ok {
		t.Error("expected GBPEUR in rates")
	}
}
func TestConversions_Create(t *testing.T) {
	srv := testhelper.New(t)
	client := newClient(t, srv)
	srv.Handle(http.MethodPost, "/v2/conversions/create", 200, testhelper.ConversionFixture())
	conv, err := client.Conversions.Create(context.Background(), conversion.CreateParams{
		BuyCurrency: currencyEUR, SellCurrency: "GBP",
		FixedSide: "buy", Amount: "10000.00", TermAgreement: true})
	if err != nil {
		t.Fatal(err)
	}
	if conv.BuyCurrency != currencyEUR {
		t.Errorf("expected %s, got %s", currencyEUR, conv.BuyCurrency)
	}
	if conv.Status != "awaiting_funds" {
		t.Errorf("expected awaiting_funds, got %s", conv.Status)
	}
}
func TestConversions_Cancel(t *testing.T) {
	srv := testhelper.New(t)
	client := newClient(t, srv)
	id := "conv-test-001"
	cancelledFixture := testhelper.ConversionFixture(map[string]interface{}{"status": "cancelled"}) //nolint:misspell
	srv.Handle(http.MethodPost, "/v2/conversions/"+id+"/cancel", 200, cancelledFixture)
	conv, err := client.Conversions.Cancel(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if conv.Status != "cancelled" { //nolint:misspell
		t.Errorf("expected cancelled, got %s", conv.Status) //nolint:misspell
	}
}
func TestConversions_Split(t *testing.T) {
	srv := testhelper.New(t)
	client := newClient(t, srv)
	id := "conv-test-001"
	srv.Handle(http.MethodPost, "/v2/conversions/"+id+"/split", 200, map[string]interface{}{
		"parent_conversion": testhelper.ConversionFixture(map[string]interface{}{"client_buy_amount": "8000.00"}),
		"child_conversion":  testhelper.ConversionFixture(map[string]interface{}{"client_buy_amount": "2000.00"}),
	})
	result, err := client.Conversions.Split(context.Background(), id, "2000.00")
	if err != nil {
		t.Fatal(err)
	}
	if result.ChildConversion.ClientBuyAmount != "2000.00" {
		t.Errorf("expected 2000.00, got %s", result.ChildConversion.ClientBuyAmount)
	}
}
func TestBeneficiaries_Create(t *testing.T) {
	srv := testhelper.New(t)
	client := newClient(t, srv)
	srv.Handle(http.MethodPost, "/v2/beneficiaries/create", 200, testhelper.BeneficiaryFixture())
	b, err := client.Beneficiaries.Create(context.Background(), beneficiary.CreateParams{
		BankAccountHolderName: "ACME GmbH", BankCountry: "DE",
		Currency: currencyEUR, IBAN: "DE89370400440532013000",
		PaymentTypes: []string{"regular"}})
	if err != nil {
		t.Fatal(err)
	}
	if b.BankAccountHolderName != "ACME GmbH" {
		t.Errorf("expected ACME GmbH, got %s", b.BankAccountHolderName)
	}
}
func TestBeneficiaries_Delete(t *testing.T) {
	srv := testhelper.New(t)
	client := newClient(t, srv)
	id := "bene-test-001"
	srv.Handle(http.MethodPost, "/v2/beneficiaries/delete/"+id, 200, testhelper.BeneficiaryFixture())
	b, err := client.Beneficiaries.Delete(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if b == nil {
		t.Error("expected non-nil beneficiary")
	}
}
func TestPayments_Create(t *testing.T) {
	srv := testhelper.New(t)
	client := newClient(t, srv)
	srv.HandleFunc("/v2/payments/create", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		if r.Header.Get("X-Auth-Token") == "" {
			w.WriteHeader(401)
			return
		}
		if r.FormValue("currency") == "" {
			w.WriteHeader(400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(testhelper.PaymentFixture()); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	p, err := client.Payments.Create(context.Background(), payment.CreateParams{
		Currency: currencyEUR, BeneficiaryID: "bene-uuid",
		Amount: "10000.00", Reason: "Invoice", Reference: "INV-001"})
	if err != nil {
		t.Fatal(err)
	}
	if p.Status != "ready_to_send" {
		t.Errorf("expected ready_to_send, got %s", p.Status)
	}
}
func TestPayments_Validate_SCA(t *testing.T) {
	srv := testhelper.New(t)
	client := newClient(t, srv)
	scaBody := map[string]interface{}{
		"id":  "val-uuid",
		"sca": map[string]interface{}{"required": true, "id": "sca-abc", "type": "SMS"},
	}
	srv.Handle(http.MethodPost, "/v2/payments/validate", 200, scaBody)
	result, err := client.Payments.Validate(context.Background(), payment.CreateParams{
		Currency: currencyEUR, BeneficiaryID: "bene",
		Amount: "5000.00", Reason: "Test", Reference: "REF"})
	if err != nil {
		t.Fatal(err)
	}
	if !result.SCA.Required {
		t.Error("expected SCA required")
	}
	if result.SCA.Type != "SMS" {
		t.Errorf("expected SMS, got %s", result.SCA.Type)
	}
}
func TestPayments_Authorize(t *testing.T) {
	srv := testhelper.New(t)
	client := newClient(t, srv)
	authoriseBody := map[string]interface{}{ //nolint:misspell
		"authorised_payments":     []interface{}{}, //nolint:misspell
		"not_authorised_payments": []interface{}{}, //nolint:misspell
	}
	srv.Handle(http.MethodPost, "/v2/payments/authorise", 200, authoriseBody) //nolint:misspell
	result, err := client.Payments.Authorise(                                 //nolint:misspell
		context.Background(), []string{"pay-1", "pay-2"})
	if err != nil {
		t.Fatal(err)
	}
	if result == nil {
		t.Error("expected non-nil result")
	}
}
func TestTransfers_Create(t *testing.T) {
	srv := testhelper.New(t)
	client := newClient(t, srv)
	srv.Handle(http.MethodPost, "/v2/transfers/create", 200, testhelper.TransferFixture())
	tx, err := client.Transfers.Create(context.Background(), transfer.CreateParams{
		SourceAccountID: "src", DestinationAccountID: "dst",
		Currency: currencyEUR, Amount: "5000.00"})
	if err != nil {
		t.Fatal(err)
	}
	if tx.Status != "completed" {
		t.Errorf("expected completed, got %s", tx.Status)
	}
}
func TestTransfers_Cancel(t *testing.T) {
	srv := testhelper.New(t)
	client := newClient(t, srv)
	id := "tx-cancel-333"
	txCancelFixture := testhelper.TransferFixture(map[string]interface{}{"status": "cancelled"}) //nolint:misspell
	srv.Handle(http.MethodPost, "/v2/transfers/"+id+"/cancel", 200, txCancelFixture)
	tx, err := client.Transfers.Cancel(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if tx.Status != "cancelled" { //nolint:misspell
		t.Errorf("expected cancelled, got %s", tx.Status) //nolint:misspell
	}
}
func TestRetry_On500Succeeds(t *testing.T) {
	srv := testhelper.New(t)
	callCount := 0
	srv.HandleFunc("/v2/balances/"+currencyEUR, func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.Header().Set("Content-Type", "application/json")
		if callCount < 3 {
			w.WriteHeader(500)
			if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
				t.Logf("encode error body: %v", err)
			}
			return
		}
		if err := json.NewEncoder(w).Encode(testhelper.BalanceFixture(currencyEUR)); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	client, err := cc.NewClient("test@example.com", "test-api-key",
		cc.WithBaseURL(srv.URL), cc.WithMaxRetries(5),
		cc.WithRetryBaseDelay(1*time.Millisecond), cc.WithRetryMaxDelay(5*time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}
	bal, err := client.Balances.Get(context.Background(), currencyEUR)
	if err != nil {
		t.Fatalf("expected success after retries: %v", err)
	}
	if bal.Currency != currencyEUR {
		t.Errorf("expected EUR, got %s", bal.Currency)
	}
	if callCount != 3 {
		t.Errorf("expected 3 calls, got %d", callCount)
	}
}
func TestRetry_NoRetryOn400(t *testing.T) {
	srv := testhelper.New(t)
	client := newClient(t, srv)
	callCount := 0
	srv.HandleFunc("/v2/balances/"+currencyEUR, func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(400)
		if err := json.NewEncoder(w).Encode(testhelper.APIErrorBody("bad_request", "currency", "invalid", "Invalid")); err != nil {
			t.Logf("encode error body: %v", err)
		}
	})
	_, err := client.Balances.Get(context.Background(), currencyEUR)
	var badReqErr *shared.BadRequestError
	if !errors.As(err, &badReqErr) {
		t.Errorf("expected *BadRequestError, got %T", err)
	}
	if callCount != 1 {
		t.Errorf("expected exactly 1 call, got %d", callCount)
	}
}
func TestRetry_ContextCancellation(t *testing.T) {
	srv := testhelper.New(t)
	srv.HandleFunc("/v2/balances/"+currencyEUR, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(500)
		if err := json.NewEncoder(w).Encode(map[string]interface{}{}); err != nil {
			t.Logf("encode error body: %v", err)
		}
	})
	client, err := cc.NewClient("test@example.com", "test-api-key",
		cc.WithBaseURL(srv.URL), cc.WithMaxRetries(10),
		cc.WithRetryBaseDelay(500*time.Millisecond), cc.WithRetryMaxDelay(5*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	_, err = client.Balances.Get(ctx, currencyEUR)
	if err == nil {
		t.Fatal("expected context cancellation error")
	}
}
func TestReference_GetAvailableCurrencies(t *testing.T) {
	srv := testhelper.New(t)
	client := newClient(t, srv)
	currenciesBody := map[string]interface{}{
		"currencies": []interface{}{
			map[string]interface{}{"code": "GBP"},
			map[string]interface{}{"code": currencyEUR},
		},
	}
	srv.Handle(http.MethodGet, "/v2/reference/currencies", 200, currenciesBody)
	result, err := client.Reference.GetAvailableCurrencies(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	currencies, ok := result["currencies"].([]interface{})
	if !ok || len(currencies) != 2 {
		t.Errorf("expected 2 currencies, got %v", result)
	}
}
func TestTransactions_Get(t *testing.T) {
	srv := testhelper.New(t)
	client := newClient(t, srv)
	id := "txn-abc-999"
	srv.Handle(http.MethodGet, "/v2/transactions/"+id, 200, testhelper.TransactionFixture())
	txn, err := client.Transactions.Get(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if txn.Type != "credit" {
		t.Errorf("expected credit, got %s", txn.Type)
	}
}
