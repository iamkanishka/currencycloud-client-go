package unit_test

import (
	"testing"

	httpinfra "github.com/iamkanishka/currencycloud-client-go/infrastructure/http"
)

func TestParams_Basic(t *testing.T) {
	p := httpinfra.Params("currency", "EUR", "status", "enabled")
	if p.Get("currency") != "EUR" {
		t.Errorf("expected EUR, got %s", p.Get("currency"))
	}
}

func TestParams_SkipsEmpty(t *testing.T) {
	p := httpinfra.Params("currency", "EUR", "empty", "")
	if p.Has("empty") {
		t.Error("empty should be omitted")
	}
}

func TestParams_OddPanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic for odd args")
		}
	}()

	odd := []string{}
	odd = append(odd, "a", "b", "c")

	httpinfra.Params(odd...)
}

func TestFromMap_Basic(t *testing.T) {
	p := httpinfra.FromMap(map[string]string{"currency": "GBP", "amount": ""})
	if p.Get("currency") != "GBP" {
		t.Errorf("expected GBP, got %s", p.Get("currency"))
	}
	if p.Has("amount") {
		t.Error("empty amount should be omitted")
	}
}

func TestStructToValues_Basic(t *testing.T) {
	type S struct {
		Currency string `form:"currency"`
		Amount   string `form:"amount,omitempty"`
	}
	p := httpinfra.StructToValues(S{Currency: "EUR", Amount: ""})
	if p.Get("currency") != "EUR" {
		t.Errorf("expected EUR, got %s", p.Get("currency"))
	}
	if p.Has("amount") {
		t.Error("omitempty empty should be excluded")
	}
}

func TestStructToValues_Bool(t *testing.T) {
	type S struct {
		Flag bool `form:"flag"`
	}
	p := httpinfra.StructToValues(S{Flag: true})
	if p.Get("flag") != "true" {
		t.Errorf("expected true, got %s", p.Get("flag"))
	}
}

func TestStructToValues_DashIgnored(t *testing.T) {
	type S struct {
		Hidden string `form:"-"`
		Shown  string `form:"shown"`
	}
	p := httpinfra.StructToValues(S{Hidden: "secret", Shown: "visible"})
	if p.Has("hidden") || p.Has("-") {
		t.Error(`form:"-" field should be excluded`)
	}
	if p.Get("shown") != "visible" {
		t.Errorf("expected visible, got %s", p.Get("shown"))
	}
}

func TestStructToValues_Nil(t *testing.T) {
	p := httpinfra.StructToValues(nil)
	if len(p) != 0 {
		t.Errorf("nil input should return empty Values")
	}
}

func TestStructToValues_Pointer(t *testing.T) {
	type S struct {
		Currency string `form:"currency"`
	}
	p := httpinfra.StructToValues(&S{Currency: "USD"})
	if p.Get("currency") != "USD" {
		t.Errorf("expected USD, got %s", p.Get("currency"))
	}
}
