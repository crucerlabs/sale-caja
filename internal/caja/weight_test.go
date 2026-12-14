package caja_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"modulo/kit/sale"
)

func TestTheOwnerChoosesHowEachProductIsSold(t *testing.T) {
	m := newModule(t)
	install := uuid.New()
	m.core.SignIn(&sale.Merchant{InstallID: install})
	for body, want := range map[string]int{
		`{"name":"Jamón","price_cents":18000,"kind":"weight"}`: 201,
		`{"name":"Coca","price_cents":2200,"kind":"unit"}`:     201,
		`{"name":"Huevo","price_cents":400}`:                   201,
		`{"name":"Caja","price_cents":400,"kind":"box"}`:       400,
	} {
		if w := m.do("POST", "/settings/products", body); w.Code != want {
			t.Errorf("%s: %d, want %d", body, w.Code, want)
		}
	}
	w := m.do("GET", "/team/products?install_id="+install.String(), "")
	for _, want := range []string{`"name":"Jamón","price_cents":18000,"favorite":false,"kind":"weight"`, `"name":"Huevo","price_cents":400,"favorite":false,"kind":"unit"`} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("missing %s in %s", want, w.Body)
		}
	}
}

func TestTheServerPricesWeightAndFreeAmounts(t *testing.T) {
	m := newModule(t)
	install := uuid.New()
	jamon := m.addProduct(t, install, `{"name":"Jamón","price_cents":18000,"kind":"weight"}`)
	cheap := m.addProduct(t, install, `{"name":"Sal","price_cents":199,"kind":"weight"}`)
	// At $10/kg, amount_cents of 2^61+8 times 1000 wraps around to 8 g if it is not bounded first.
	tenPesos := m.addProduct(t, install, `{"name":"Hielo","price_cents":1000,"kind":"weight"}`)
	coca := m.addProduct(t, install, `{"name":"Coca","price_cents":2200}`)
	for _, c := range []struct {
		name    string
		lines   string
		total   int64
		concept string
	}{
		{"grams", `[{"product_id":"` + jamon.String() + `","grams":250}]`, 4500, "250 g Jamón"},
		{"pesos are charged exactly", `[{"product_id":"` + jamon.String() + `","amount_cents":3000}]`, 3000, "167 g Jamón"},
		{"rounds to the nearest cent", `[{"product_id":"` + cheap.String() + `","grams":333}]`, 66, "333 g Sal"},
		{"kilos", `[{"product_id":"` + jamon.String() + `","grams":1250}]`, 22500, "1.25 kg Jamón"},
		{"free amount", `[{"amount_cents":1050}]`, 1050, "Varios"},
		{"all together", `[{"product_id":"` + coca.String() + `","quantity":2},{"product_id":"` + jamon.String() + `","grams":250},{"amount_cents":1000}]`, 9900, "2 Coca, 250 g Jamón, Varios"},
	} {
		if w := m.do("POST", "/sales", sellBody(install, c.lines)); w.Code != http.StatusCreated {
			t.Fatalf("%s: %d %s", c.name, w.Code, w.Body)
		}
		sent := m.core.Proposals()
		if last := sent[len(sent)-1]; last.AmountCents != c.total || last.Concept != c.concept {
			t.Errorf("%s: proposed %d %q, want %d %q", c.name, last.AmountCents, last.Concept, c.total, c.concept)
		}
	}
	var grams int64
	if err := m.db.QueryRow(t.Context(), `SELECT (lines->0->>'grams')::bigint FROM sales WHERE total_cents = 3000`).Scan(&grams); err != nil || grams != 167 {
		t.Errorf("a sale in pesos keeps %d grams for the stock (%v), want 167", grams, err)
	}

	proposed := len(m.core.Proposals())
	for name, lines := range map[string]string{
		"grams and pesos":          `[{"product_id":"` + jamon.String() + `","grams":250,"amount_cents":3000}]`,
		"neither grams nor pesos":  `[{"product_id":"` + jamon.String() + `"}]`,
		"over 50 kg":               `[{"product_id":"` + jamon.String() + `","grams":50001}]`,
		"negative grams":           `[{"product_id":"` + jamon.String() + `","grams":-1}]`,
		"pesos that weigh nothing": `[{"product_id":"` + jamon.String() + `","amount_cents":1}]`,
		"grams that cost nothing":  `[{"product_id":"` + cheap.String() + `","grams":2}]`,
		"pesos over 50 kg":         `[{"product_id":"` + jamon.String() + `","amount_cents":900100}]`,
		// Eight of them also wrap the bill's total back under its limit.
		"pesos that overflow":       "[" + strings.TrimSuffix(strings.Repeat(`{"product_id":"`+tenPesos.String()+`","amount_cents":2305843009213693960},`, 8), ",") + "]",
		"grams that overflow":       `[{"product_id":"` + tenPesos.String() + `","grams":2305843009213693960}]`,
		"free amount of zero":       `[{"amount_cents":0}]`,
		"free amount over $10,000":  `[{"amount_cents":1000001}]`,
		"free amount with grams":    `[{"amount_cents":1000,"grams":5}]`,
		"free amount with quantity": `[{"amount_cents":1000,"quantity":5}]`,
	} {
		if w := m.do("POST", "/sales", sellBody(install, lines)); w.Code != http.StatusBadRequest {
			t.Errorf("%s: %d %s", name, w.Code, w.Body)
		}
	}
	// The register sends lines that match its catalog: a mismatch means the owner changed how it is sold.
	for name, lines := range map[string]string{
		"quantity on a weight product": `[{"product_id":"` + jamon.String() + `","quantity":2}]`,
		"grams on a unit product":      `[{"product_id":"` + coca.String() + `","grams":250}]`,
		"pesos on a unit product":      `[{"product_id":"` + coca.String() + `","amount_cents":250}]`,
	} {
		if w := m.do("POST", "/sales", sellBody(install, lines)); w.Code != http.StatusConflict {
			t.Errorf("%s: %d %s", name, w.Code, w.Body)
		}
	}
	if got := len(m.core.Proposals()); got != proposed {
		t.Errorf("%d invalid sales reached SALE", got-proposed)
	}
}
