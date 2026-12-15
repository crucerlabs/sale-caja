package caja_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"modulo/kit/sale"
)

func TestEachBarcodeBelongsToOneProductPerStore(t *testing.T) {
	m := newModule(t)
	install, other := uuid.New(), uuid.New()
	m.addProduct(t, other, `{"name":"Coca","price_cents":2200,"barcode":"7501055300075"}`)
	coca := m.addProduct(t, install, `{"name":"Coca","price_cents":2200,"barcode":" 7501055300075 "}`)
	m.addProduct(t, install, `{"name":"Bolillo","price_cents":300,"barcode":""}`)
	m.addProduct(t, install, `{"name":"Telera","price_cents":400}`)

	team := m.do("GET", "/team/products?install_id="+install.String(), "").Body.String()
	if !strings.Contains(team, `"barcode":"7501055300075"`) || !strings.Contains(team, `"barcode":""`) {
		t.Errorf("the register cannot match scanned codes: %s", team)
	}

	m.core.SignIn(&sale.Merchant{InstallID: install})
	for body, want := range map[string]int{
		`{"name":"X","price_cents":1,"barcode":"abc"}`:             http.StatusBadRequest,
		`{"name":"X","price_cents":1,"barcode":"1234567"}`:         http.StatusBadRequest,
		`{"name":"X","price_cents":1,"barcode":"123456789012345"}`: http.StatusBadRequest,
		`{"name":"X","price_cents":1,"barcode":"7501055300075"}`:   http.StatusConflict,
	} {
		w := m.do("POST", "/settings/products", body)
		if w.Code != want {
			t.Errorf("%s: %d, want %d", body, w.Code, want)
		}
		if w.Code == http.StatusConflict && !strings.Contains(w.Body.String(), "código") {
			t.Errorf("%s: %s", body, w.Body)
		}
	}
	telera := m.addProduct(t, install, `{"name":"Leche","price_cents":2900,"barcode":"7501020565937"}`)
	if w := m.do("PUT", "/settings/products/"+telera.String(), `{"name":"Leche","price_cents":2900,"barcode":"7501055300075"}`); w.Code != http.StatusConflict {
		t.Errorf("a code taken by another product: %d", w.Code)
	}
	if w := m.do("DELETE", "/settings/products/"+coca.String(), ""); w.Code != http.StatusNoContent {
		t.Fatal(w.Code)
	}
	// A removed product frees its code for whatever replaces it on the shelf.
	m.addProduct(t, install, `{"name":"Coca nueva","price_cents":2300,"barcode":"7501055300075"}`)
}
