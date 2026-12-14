package caja_test

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"modulo/internal/caja"
	"modulo/kit/sale"
	"modulo/kit/saletest"
	"modulo/migrations"
)

type module struct {
	core     *saletest.Core
	db       *pgxpool.Pool
	register *caja.Service
	routes   *http.ServeMux
}

func newModule(t *testing.T) module {
	t.Helper()
	db, core := saletest.DB(t, migrations.FS), saletest.NewCore(t)
	origins := sale.Origins{Customer: "https://sale.example", Team: "https://cobros.example", Merchant: "https://negocio.example"}
	register := caja.New(db, core.Client(t, "caja"), origins, slog.New(slog.DiscardHandler))
	routes := http.NewServeMux()
	register.Routes(routes)
	return module{core: core, db: db, register: register, routes: routes}
}

func (m module) do(method, path, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	m.routes.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	return w
}

// addProduct signs in as the owner of install and saves a product through the owner's route.
func (m module) addProduct(t *testing.T, install uuid.UUID, body string) uuid.UUID {
	t.Helper()
	m.core.SignIn(&sale.Merchant{InstallID: install})
	w := m.do("POST", "/settings/products", body)
	if w.Code != http.StatusCreated {
		t.Fatalf("add %s: %d %s", body, w.Code, w.Body)
	}
	var created struct{ ID uuid.UUID }
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	return created.ID
}

func (m module) receiver(t *testing.T) http.Handler {
	t.Helper()
	receiver, err := sale.Receiver(m.db, slog.New(slog.DiscardHandler), "caja", saletest.Secret, sale.Handlers{sale.PaymentPaid: m.register.MarkPaid})
	if err != nil {
		t.Fatal(err)
	}
	return receiver
}

func sellBody(install uuid.UUID, lines string) string {
	return `{"install_id":"` + install.String() + `","lines":` + lines + `}`
}

func TestOnlyTheOwnerEditsTheCatalog(t *testing.T) {
	m := newModule(t)
	if w := m.do("POST", "/settings/products", `{"name":"Coca 600","price_cents":2200}`); w.Code != http.StatusUnauthorized {
		t.Errorf("without a pass: %d", w.Code)
	}
	mine, other := uuid.New(), uuid.New()
	theirs := m.addProduct(t, other, `{"name":"Huevo","price_cents":400}`)
	m.core.SignIn(&sale.Merchant{InstallID: mine})
	for body, want := range map[string]int{
		`{"name":"","price_cents":2200}`:                                400,
		`{"name":"   ","price_cents":2200}`:                             400,
		`{"name":"` + strings.Repeat("ñ", 41) + `","price_cents":2200}`: 400,
		`{"name":"Coca 600","price_cents":0}`:                           400,
		`{"name":"Coca 600","price_cents":-5}`:                          400,
		`{"name":"Coca 600","price_cents":1000001}`:                     400,
		`{"name":"` + strings.Repeat("ñ", 40) + `","price_cents":2200}`: 201,
		`{"name":"  Coca 600  ","price_cents":2200,"favorite":true}`:    201,
	} {
		if w := m.do("POST", "/settings/products", body); w.Code != want {
			t.Errorf("%s: %d, want %d", body, w.Code, want)
		}
	}
	for method, path := range map[string]string{"PUT": "/settings/products/" + theirs.String(), "DELETE": "/settings/products/" + theirs.String()} {
		if w := m.do(method, path, `{"name":"Mío","price_cents":1}`); w.Code != http.StatusNotFound {
			t.Errorf("%s another merchant's product: %d", method, w.Code)
		}
	}
	w := m.do("GET", "/settings/products", "")
	if !strings.Contains(w.Body.String(), `"name":"Coca 600","price_cents":2200,"favorite":true`) || strings.Contains(w.Body.String(), "Huevo") {
		t.Errorf("listed %s", w.Body)
	}
	if w := m.do("GET", "/team/products?install_id="+other.String(), ""); !strings.Contains(w.Body.String(), `"name":"Huevo"`) {
		t.Errorf("changed another merchant's catalog: %s", w.Body)
	}
}

func TestTheOwnerChangesAndRemovesProducts(t *testing.T) {
	m := newModule(t)
	install := uuid.New()
	id := m.addProduct(t, install, `{"name":"Coca 600","price_cents":2200}`)
	if w := m.do("PUT", "/settings/products/"+id.String(), `{"name":"Coca 600 ml","price_cents":2300,"favorite":true}`); w.Code != http.StatusNoContent {
		t.Fatalf("update: %d %s", w.Code, w.Body)
	}
	if w := m.do("GET", "/team/products?install_id="+install.String(), ""); !strings.Contains(w.Body.String(), `"name":"Coca 600 ml","price_cents":2300,"favorite":true`) {
		t.Errorf("after update: %s", w.Body)
	}
	if w := m.do("DELETE", "/settings/products/"+id.String(), ""); w.Code != http.StatusNoContent {
		t.Fatalf("remove: %d", w.Code)
	}
	if w := m.do("GET", "/team/products?install_id="+install.String(), ""); strings.Contains(w.Body.String(), "Coca") {
		t.Errorf("a removed product is still offered: %s", w.Body)
	}
	// The register may have been open for hours: it is told to reload, not that the bill broke a limit.
	if w := m.do("POST", "/sales", sellBody(install, `[{"product_id":"`+id.String()+`","quantity":1}]`)); w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "Cambiaron los productos") {
		t.Errorf("sold a removed product: %d %s", w.Code, w.Body)
	}
}

func TestTheServerPricesTheSale(t *testing.T) {
	m := newModule(t)
	install := uuid.New()
	coca := m.addProduct(t, install, `{"name":"Coca 600","price_cents":2200}`)
	huevo := m.addProduct(t, install, `{"name":"Huevo","price_cents":400}`)
	w := m.do("POST", "/sales", sellBody(install, `[{"product_id":"`+coca.String()+`","quantity":2},{"product_id":"`+huevo.String()+`","quantity":6,"price_cents":1}]`))
	if w.Code != http.StatusCreated {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	sent := m.core.Proposals()
	if len(sent) != 1 || sent[0].AmountCents != 6800 || sent[0].Concept != "2 Coca 600, 6 Huevo" || sent[0].InstallID != install {
		t.Errorf("proposed %+v", sent)
	}
	var total int64
	if err := m.db.QueryRow(t.Context(), `SELECT total_cents FROM sales WHERE install_id = $1`, install).Scan(&total); err != nil || total != 6800 {
		t.Errorf("saved %d %v", total, err)
	}

	other := m.addProduct(t, uuid.New(), `{"name":"Ajeno","price_cents":100}`)
	tooMany := "[" + strings.TrimSuffix(strings.Repeat(`{"product_id":"`+coca.String()+`","quantity":1},`, 51), ",") + "]"
	for name, lines := range map[string]string{
		"no lines":             `[]`,
		"too many lines":       tooMany,
		"zero quantity":        `[{"product_id":"` + coca.String() + `","quantity":0}]`,
		"negative quantity":    `[{"product_id":"` + coca.String() + `","quantity":-1}]`,
		"huge quantity":        `[{"product_id":"` + coca.String() + `","quantity":1000}]`,
		"total over the limit": `[{"product_id":"` + coca.String() + `","quantity":999},{"product_id":"` + coca.String() + `","quantity":999},{"product_id":"` + coca.String() + `","quantity":999}]`,
	} {
		if w := m.do("POST", "/sales", sellBody(install, lines)); w.Code != http.StatusBadRequest {
			t.Errorf("%s: %d", name, w.Code)
		}
	}
	for name, lines := range map[string]string{
		"unknown product":    `[{"product_id":"` + uuid.NewString() + `","quantity":1}]`,
		"another merchant's": `[{"product_id":"` + other.String() + `","quantity":1}]`,
	} {
		if w := m.do("POST", "/sales", sellBody(install, lines)); w.Code != http.StatusConflict {
			t.Errorf("%s: %d", name, w.Code)
		}
	}
	if w := m.do("POST", "/sales", `{`); w.Code != http.StatusBadRequest {
		t.Errorf("unreadable body: %d", w.Code)
	}
	if got := len(m.core.Proposals()); got != 1 {
		t.Errorf("%d proposals reached SALE, want 1", got)
	}
}

func TestTheConceptFitsWhatSaleAccepts(t *testing.T) {
	m := newModule(t)
	install := uuid.New()
	long := m.addProduct(t, install, `{"name":"Jabón de lavandería en barra ñandú","price_cents":1500}`)
	coca := m.addProduct(t, install, `{"name":"Coca 600","price_cents":2200}`)
	if w := m.do("POST", "/sales", sellBody(install, `[{"product_id":"`+long.String()+`","quantity":1},{"product_id":"`+coca.String()+`","quantity":1}]`)); w.Code != http.StatusCreated {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	concept := []rune(m.core.Proposals()[0].Concept)
	if len(concept) != 40 || concept[39] != '…' {
		t.Errorf("concept %q has %d characters", string(concept), len(concept))
	}
}

func TestWhatSaleRejectsIsToldAndNotSaved(t *testing.T) {
	m := newModule(t)
	install := uuid.New()
	coca := m.addProduct(t, install, `{"name":"Coca 600","price_cents":2200}`)
	m.core.Reject("Este QR está en pausa.")
	w := m.do("POST", "/sales", sellBody(install, `[{"product_id":"`+coca.String()+`","quantity":1}]`))
	if w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "Este QR está en pausa.") {
		t.Errorf("%d %s", w.Code, w.Body)
	}
	var saved int
	if err := m.db.QueryRow(t.Context(), `SELECT count(*) FROM sales`).Scan(&saved); err != nil || saved != 0 {
		t.Errorf("saved %d sales SALE rejected: %v", saved, err)
	}
}

func TestOnlyPaymentPaidMarksASalePaid(t *testing.T) {
	m := newModule(t)
	install := uuid.New()
	coca := m.addProduct(t, install, `{"name":"Coca 600","price_cents":2200}`)
	for range 2 {
		if w := m.do("POST", "/sales", sellBody(install, `[{"product_id":"`+coca.String()+`","quantity":1}]`)); w.Code != http.StatusCreated {
			t.Fatalf("%d %s", w.Code, w.Body)
		}
	}
	receiver := m.receiver(t)
	paid := sale.Payment{InstallID: install, PaymentID: uuid.New(), AmountCents: 1, Metadata: m.core.Proposals()[0].Metadata}
	elsewhere := sale.Payment{InstallID: uuid.New(), PaymentID: uuid.New(), Metadata: m.core.Proposals()[1].Metadata}
	for _, e := range []struct {
		id   string
		data sale.Payment
	}{{"evt_1", paid}, {"evt_1", paid}, {"evt_2", elsewhere}, {"evt_3", sale.Payment{InstallID: install}}} {
		if status := saletest.SendEvent(t, receiver, e.id, sale.PaymentPaid, e.data); status != http.StatusNoContent {
			t.Errorf("%s: %d", e.id, status)
		}
	}
	var paidSales int
	var total int64
	if err := m.db.QueryRow(t.Context(), `SELECT count(*), coalesce(sum(total_cents), 0) FROM sales WHERE paid_at IS NOT NULL`).Scan(&paidSales, &total); err != nil || paidSales != 1 || total != 2200 {
		t.Errorf("%d paid sales for %d cents (%v), want 1 for 2200", paidSales, total, err)
	}
}

func TestEachScreenOpensOnlyFromItsApp(t *testing.T) {
	m := newModule(t)
	for path, origin := range map[string]string{
		"/team?install_id=" + uuid.NewString(): "https://cobros.example", "/settings": "https://negocio.example",
	} {
		w := m.do("GET", path, "")
		if policy := w.Header().Get("Content-Security-Policy"); w.Code != 200 || !strings.HasSuffix(policy, "frame-ancestors "+origin) {
			t.Errorf("%s: %d %q", path, w.Code, policy)
		}
	}
	for _, path := range []string{"/team", "/team/products", "/team/products?install_id=nope"} {
		if w := m.do("GET", path, ""); w.Code != http.StatusNotFound {
			t.Errorf("%s without an install: %d", path, w.Code)
		}
	}
}
