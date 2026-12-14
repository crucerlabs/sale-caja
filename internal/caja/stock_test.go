package caja_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

	"modulo/kit/sale"
	"modulo/kit/saletest"
)

// sell proposes a bill and returns the payment SALE would send once it is paid.
func (m module) sell(t *testing.T, install uuid.UUID, lines string) sale.Payment {
	t.Helper()
	if w := m.do("POST", "/sales", sellBody(install, lines)); w.Code != http.StatusCreated {
		t.Fatalf("sell %s: %d %s", lines, w.Code, w.Body)
	}
	sent := m.core.Proposals()
	return sale.Payment{InstallID: install, PaymentID: uuid.New(), AmountCents: 1, Metadata: sent[len(sent)-1].Metadata}
}

func (m module) stock(t *testing.T, id uuid.UUID) *int64 {
	t.Helper()
	var stock *int64
	if err := m.db.QueryRow(t.Context(), `SELECT stock FROM products WHERE id = $1`, id).Scan(&stock); err != nil {
		t.Fatal(err)
	}
	return stock
}

func wantStock(t *testing.T, name string, got *int64, want int64) {
	t.Helper()
	if got == nil || *got != want {
		t.Errorf("%s: stock %v, want %d", name, got, want)
	}
}

func TestOnlyPaidSalesTakeFromTheStockOnce(t *testing.T) {
	m := newModule(t)
	install := uuid.New()
	coca := m.addProduct(t, install, `{"name":"Coca","price_cents":2200}`)
	jamon := m.addProduct(t, install, `{"name":"Jamón","price_cents":18000,"kind":"weight"}`)
	untracked := m.addProduct(t, install, `{"name":"Chicle","price_cents":100}`)
	for id, count := range map[uuid.UUID]string{coca: "3", jamon: "1000"} {
		if w := m.do("PUT", "/settings/products/"+id.String()+"/stock", `{"count":`+count+`}`); w.Code != http.StatusNoContent {
			t.Fatalf("count: %d %s", w.Code, w.Body)
		}
	}
	m.sell(t, install, `[{"product_id":"`+coca.String()+`","quantity":1}]`) // never paid
	paid := m.sell(t, install, `[{"product_id":"`+coca.String()+`","quantity":2},{"product_id":"`+jamon.String()+`","amount_cents":3000},{"product_id":"`+untracked.String()+`","quantity":5},{"amount_cents":500}]`)
	again := m.sell(t, install, `[{"product_id":"`+coca.String()+`","quantity":2}]`)

	receiver := m.receiver(t)
	for _, e := range []struct {
		id   string
		data sale.Payment
	}{{"evt_1", paid}, {"evt_1", paid}, {"evt_2", paid}, {"evt_3", again}} {
		if status := saletest.SendEvent(t, receiver, e.id, sale.PaymentPaid, e.data); status != http.StatusNoContent {
			t.Errorf("%s: %d", e.id, status)
		}
	}
	// 3 - 2 - 2: selling what the count says is not there is allowed and shows as negative.
	wantStock(t, "pieces", m.stock(t, coca), -1)
	wantStock(t, "grams sold in pesos", m.stock(t, jamon), 1000-167)
	if got := m.stock(t, untracked); got != nil {
		t.Errorf("an untracked product got a stock of %d", *got)
	}
}

func TestOnlyTheOwnerChangesTheStock(t *testing.T) {
	m := newModule(t)
	install, other := uuid.New(), uuid.New()
	theirs := m.addProduct(t, other, `{"name":"Ajeno","price_cents":100}`)
	m.core.SignIn(nil)
	if w := m.do("POST", "/settings/products/"+theirs.String()+"/stock", `{"received":5}`); w.Code != http.StatusUnauthorized {
		t.Errorf("without a pass: %d", w.Code)
	}
	coca := m.addProduct(t, install, `{"name":"Coca","price_cents":2200}`)
	for _, c := range []struct {
		method, body string
		want         int
	}{
		{"POST", `{"received":5}`, 204},
		{"POST", `{"received":7}`, 204},
		{"POST", `{"received":0}`, 400},
		{"POST", `{"received":-3}`, 400},
		{"POST", `{"received":1000000001}`, 400},
		{"PUT", `{"count":-1}`, 400},
		{"PUT", `{"count":1000000001}`, 400},
	} {
		w := m.do(c.method, "/settings/products/"+coca.String()+"/stock", c.body)
		if w.Code != c.want {
			t.Errorf("%s %s: %d, want %d", c.method, c.body, w.Code, c.want)
		}
		// The stock form has no name or price: its error speaks of quantities.
		if w.Code == http.StatusBadRequest && !strings.Contains(w.Body.String(), "cantidad") {
			t.Errorf("%s %s: %s", c.method, c.body, w.Body)
		}
	}
	wantStock(t, "received twice from nothing", m.stock(t, coca), 12)
	if w := m.do("PUT", "/settings/products/"+coca.String()+"/stock", `{"count":4}`); w.Code != http.StatusNoContent {
		t.Fatalf("count: %d", w.Code)
	}
	wantStock(t, "counted", m.stock(t, coca), 4)
	if w := m.do("PUT", "/settings/products/"+coca.String(), `{"name":"Coca","price_cents":2200}`); w.Code != http.StatusNoContent {
		t.Fatalf("change name: %d", w.Code)
	}
	wantStock(t, "after changing the name", m.stock(t, coca), 4)
	if w := m.do("PUT", "/settings/products/"+coca.String(), `{"name":"Coca","price_cents":2200,"kind":"weight"}`); w.Code != http.StatusNoContent {
		t.Fatalf("sell by kilo: %d", w.Code)
	}
	// 4 pieces are not 4 grams: the owner counts again.
	if got := m.stock(t, coca); got != nil {
		t.Errorf("pieces kept as grams: %d", *got)
	}
	if w := m.do("PUT", "/settings/products/"+coca.String()+"/stock", `{"count":4}`); w.Code != http.StatusNoContent {
		t.Fatalf("count: %d", w.Code)
	}
	if w := m.do("PUT", "/settings/products/"+coca.String()+"/stock", `{"count":null}`); w.Code != http.StatusNoContent {
		t.Fatalf("stop counting: %d", w.Code)
	}
	if got := m.stock(t, coca); got != nil {
		t.Errorf("still counted: %d", *got)
	}
	for method, body := range map[string]string{"POST": `{"received":5}`, "PUT": `{"count":5}`} {
		if w := m.do(method, "/settings/products/"+theirs.String()+"/stock", body); w.Code != http.StatusNotFound {
			t.Errorf("%s another merchant's stock: %d", method, w.Code)
		}
	}
	if got := m.stock(t, theirs); got != nil {
		t.Errorf("changed another merchant's stock: %d", *got)
	}
}

func TestTheRegisterSeesOnlyWhatIsRunningLow(t *testing.T) {
	m := newModule(t)
	install := uuid.New()
	low := m.addProduct(t, install, `{"name":"Coca","price_cents":2200,"low_stock_at":2}`)
	fine := m.addProduct(t, install, `{"name":"Huevo","price_cents":400,"low_stock_at":2}`)
	negative := m.addProduct(t, install, `{"name":"Pan","price_cents":300}`)
	m.addProduct(t, install, `{"name":"Chicle","price_cents":100,"low_stock_at":2}`) // not counted: never low
	for id, count := range map[uuid.UUID]int64{low: 2, fine: 30, negative: 0} {
		if w := m.do("PUT", "/settings/products/"+id.String()+"/stock", `{"count":`+strconv.FormatInt(count, 10)+`}`); w.Code != http.StatusNoContent {
			t.Fatal(w.Code)
		}
	}
	paid := m.sell(t, install, `[{"product_id":"`+negative.String()+`","quantity":1}]`)
	saletest.SendEvent(t, m.receiver(t), "evt_1", sale.PaymentPaid, paid)

	team := m.do("GET", "/team/products?install_id="+install.String(), "").Body.String()
	var listed struct {
		Products []struct {
			Name string
			Low  bool
		}
	}
	if err := json.Unmarshal([]byte(team), &listed); err != nil {
		t.Fatal(err)
	}
	isLow := map[string]bool{}
	for _, p := range listed.Products {
		isLow[p.Name] = p.Low
	}
	if want := map[string]bool{"Coca": true, "Huevo": false, "Pan": true, "Chicle": false}; !maps.Equal(isLow, want) {
		t.Errorf("low %v, want %v", isLow, want)
	}
	if strings.Contains(team, "stock") {
		t.Errorf("the public list shows quantities: %s", team)
	}
	owner := m.do("GET", "/settings/products", "").Body.String()
	for _, want := range []string{`"name":"Coca"`, `"stock":2,"low_stock_at":2`, `"stock":-1,"low_stock_at":null`, `"stock":null,"low_stock_at":2`} {
		if !strings.Contains(owner, want) {
			t.Errorf("owner list misses %s: %s", want, owner)
		}
	}
	for body, want := range map[string]int{`{"name":"X","price_cents":1,"low_stock_at":-1}`: 400, `{"name":"X","price_cents":1,"low_stock_at":1000000001}`: 400} {
		if w := m.do("POST", "/settings/products", body); w.Code != want {
			t.Errorf("%s: %d", body, w.Code)
		}
	}
}
