package caja_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"modulo/internal/caja"
	"modulo/kit/sale"
)

func TestOnlyTheOwnerSeesWhatAProductCosts(t *testing.T) {
	m := newModule(t)
	install := uuid.New()
	coca := m.addProduct(t, install, `{"name":"Coca","price_cents":2200,"cost_cents":1500}`)
	m.addProduct(t, install, `{"name":"Bolillo","price_cents":300}`)

	if owner := m.do("GET", "/settings/products", "").Body.String(); !strings.Contains(owner, `"cost_cents":1500`) || !strings.Contains(owner, `"cost_cents":null`) {
		t.Errorf("the owner's list: %s", owner)
	}
	if team := m.do("GET", "/team/products?install_id="+install.String(), "").Body.String(); strings.Contains(team, "cost") {
		t.Errorf("the counter sees costs: %s", team)
	}

	for _, body := range []string{
		`{"name":"X","price_cents":100,"cost_cents":0}`,
		`{"name":"X","price_cents":100,"cost_cents":-5}`,
		`{"name":"X","price_cents":100,"cost_cents":1000001}`,
	} {
		if w := m.do("POST", "/settings/products", body); w.Code != http.StatusBadRequest {
			t.Errorf("%s: %d", body, w.Code)
		}
	}
	if w := m.do("PUT", "/settings/products/"+coca.String(), `{"name":"Coca","price_cents":2200}`); w.Code != http.StatusNoContent {
		t.Fatal(w.Code, w.Body)
	}
	if owner := m.do("GET", "/settings/products", "").Body.String(); strings.Contains(owner, `"cost_cents":1500`) {
		t.Errorf("an emptied cost stays: %s", owner)
	}
}

func TestEachSoldLineKeepsWhatItCost(t *testing.T) {
	m := newModule(t)
	install := uuid.New()
	coca := m.addProduct(t, install, `{"name":"Coca","price_cents":2200,"cost_cents":1500}`)
	jamon := m.addProduct(t, install, `{"name":"Jamón","price_cents":18000,"cost_cents":12000,"kind":"weight"}`)
	bolillo := m.addProduct(t, install, `{"name":"Bolillo","price_cents":300}`)
	m.sell(t, install, `[{"product_id":"`+coca.String()+`","quantity":2},{"product_id":"`+jamon.String()+`","grams":250},`+
		`{"product_id":"`+jamon.String()+`","amount_cents":3000},{"product_id":"`+bolillo.String()+`","quantity":4},{"amount_cents":500}]`)

	// Changing the cost later never changes what was sold.
	m.core.SignIn(&sale.Merchant{InstallID: install})
	if w := m.do("PUT", "/settings/products/"+coca.String(), `{"name":"Coca","price_cents":2200,"cost_cents":1900}`); w.Code != http.StatusNoContent {
		t.Fatal(w.Code)
	}
	var raw []byte
	if err := m.db.QueryRow(t.Context(), `SELECT lines FROM sales WHERE install_id = $1`, install).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	var lines []struct {
		Name      string
		CostCents *int64 `json:"cost_cents"`
	}
	if err := json.Unmarshal(raw, &lines); err != nil {
		t.Fatal(err)
	}
	// 2 × $15; 250 g at $120 a kilo; $30 of ham is 167 g, $20.04; no cost for bread or Varios.
	want := []int64{3000, 3000, 2004, -1, -1}
	for i, line := range lines {
		got := int64(-1)
		if line.CostCents != nil {
			got = *line.CostCents
		}
		if got != want[i] {
			t.Errorf("%s cost %d, want %d", line.Name, got, want[i])
		}
	}
}

func TestAListCanSayWhatEachProductCosts(t *testing.T) {
	products, _, err := caja.ReadList("nombre,precio,costo\nCoca,22,$15.50\nBolillo,3,\n")
	if err != nil {
		t.Fatal(err)
	}
	if products[0].CostCents == nil || *products[0].CostCents != 1550 || products[1].CostCents != nil {
		t.Errorf("costs: %+v", products)
	}
	if _, _, err := caja.ReadList("nombre,precio,costo\nCoca,22,quince\n"); err == nil || !strings.Contains(err.Error(), "costo") {
		t.Errorf("a cost that is no number: %v", err)
	}
}
