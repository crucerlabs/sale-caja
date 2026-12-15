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

func importBody(t *testing.T, csv string) string {
	t.Helper()
	body, err := json.Marshal(map[string]string{"csv": csv})
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func ownerProducts(t *testing.T, m module) map[string]caja.Product {
	t.Helper()
	w := m.do("GET", "/settings/products", "")
	var list struct{ Products []caja.Product }
	if err := json.Unmarshal(w.Body.Bytes(), &list); err != nil {
		t.Fatal(w.Body.String())
	}
	byName := map[string]caja.Product{}
	for _, p := range list.Products {
		byName[p.Name] = p
	}
	return byName
}

func TestImportingAListOfProducts(t *testing.T) {
	m := newModule(t)
	install := uuid.New()
	m.addProduct(t, install, `{"name":"Coca","price_cents":2200}`)

	csv := "nombre,precio,forma,código,existencias\n" +
		"Bolillo,3,pieza,,120\n" +
		"queso panela,\"$1,160.50\",kilo,,2.5\n" +
		"coca,25,,,\n" +
		"Jamón,180,kg,7501000000001,\n"
	w := m.do("POST", "/settings/products/import", importBody(t, csv))
	if w.Code != http.StatusCreated || !strings.Contains(w.Body.String(), `"added":3`) || !strings.Contains(w.Body.String(), `"skipped":["coca"]`) {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	got := ownerProducts(t, m)
	if p := got["queso panela"]; p.Kind != "weight" || p.PriceCents != 116050 || p.Stock == nil || *p.Stock != 2500 {
		t.Errorf("by weight, in kilos: %+v", p)
	}
	if p := got["Bolillo"]; p.Kind != "unit" || p.Stock == nil || *p.Stock != 120 {
		t.Errorf("by piece: %+v", p)
	}
	if p := got["Jamón"]; p.Barcode != "7501000000001" || p.Stock != nil {
		t.Errorf("with a code and nothing counted: %+v", p)
	}
	if got["Coca"].PriceCents != 2200 {
		t.Errorf("a product the store already has changed: %+v", got["Coca"])
	}

	// What Excel saves in Mexico: semicolons, a byte order mark and no header.
	w = m.do("POST", "/settings/products/import", importBody(t, "\ufeffTortillas;28;kilo\r\n\r\nLeche;29\r\n"))
	if w.Code != http.StatusCreated || !strings.Contains(w.Body.String(), `"added":2`) {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}

func TestAListWithAMistakeSavesNothing(t *testing.T) {
	m := newModule(t)
	install := uuid.New()
	m.core.SignIn(&sale.Merchant{InstallID: install})
	for csv, want := range map[string]string{
		"nombre,precio\nAzúcar,30\nArroz,abc\n":               "Renglón 3",
		"Azúcar,30\nArroz,30,caja\n":                          "Renglón 2",
		"Azúcar,30\nFrijol,40\nfrijol,42\n":                   "Renglón 3",
		"Azúcar,30,pieza,123\n":                               "Renglón 1",
		"Azúcar,30,pieza,,-4\n":                               "Renglón 1",
		"Azúcar,30,pieza,,1.5\n":                              "Renglón 1",
		",30\n":                                               "Renglón 1",
		"producto,costo\nAzúcar,30\n":                         "nombre y precio",
		"\n\n":                                                "vacía",
		strings.Repeat("Azúcar,30\n", 501):                    "500",
		"Azúcar,30,,7501000000001\nArroz,30,,7501000000001\n": "Renglón 2",
	} {
		w := m.do("POST", "/settings/products/import", importBody(t, csv))
		if w.Code != http.StatusBadRequest && w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), want) {
			t.Errorf("%.40q: %d %s, want %q", csv, w.Code, w.Body, want)
		}
	}
	if got := ownerProducts(t, m); len(got) != 0 {
		t.Errorf("saved part of a list: %v", got)
	}
}

func TestOnlyTheOwnerImports(t *testing.T) {
	m := newModule(t)
	for _, path := range []string{"/settings/products/import", "/settings/products/batch"} {
		if w := m.do("POST", path, `{}`); w.Code != http.StatusUnauthorized {
			t.Errorf("%s without a pass: %d", path, w.Code)
		}
	}
}

func TestStartingFromCommonProducts(t *testing.T) {
	m := newModule(t)
	install := uuid.New()
	m.addProduct(t, install, `{"name":"Coca","price_cents":2200}`)

	w := m.do("POST", "/settings/products/batch", `{"products":[{"name":"Bolillo","price_cents":300},{"name":"Huevo","price_cents":0}]}`)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "Huevo") {
		t.Fatalf("a product without a price: %d %s", w.Code, w.Body)
	}
	w = m.do("POST", "/settings/products/batch", `{"products":[{"name":"Bolillo","price_cents":300},{"name":"Tortillas","price_cents":2800,"kind":"weight"},{"name":"Coca","price_cents":2500}]}`)
	if w.Code != http.StatusCreated || !strings.Contains(w.Body.String(), `"added":2`) || !strings.Contains(w.Body.String(), `"skipped":["Coca"]`) {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if got := ownerProducts(t, m); len(got) != 3 || got["Tortillas"].Kind != "weight" {
		t.Errorf("%v", got)
	}
}
