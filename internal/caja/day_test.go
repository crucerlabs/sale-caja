package caja_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"modulo/internal/caja"
	"modulo/kit/sale"
	"modulo/kit/saletest"
)

func (m module) day(t *testing.T, query string) caja.DayReport {
	t.Helper()
	w := m.do("GET", "/settings/day"+query, "")
	if w.Code != http.StatusOK {
		t.Fatalf("day %s: %d %s", query, w.Code, w.Body)
	}
	var report caja.DayReport
	if err := json.Unmarshal(w.Body.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	return report
}

// paidAt pays a sale and moves its payment to a time in Mexico City, to place it in a day and an hour.
func (m module) paidAt(t *testing.T, receiver http.Handler, payment sale.Payment, mexicoCity string) {
	t.Helper()
	if status := saletest.SendEvent(t, receiver, uuid.NewString(), sale.PaymentPaid, payment); status != http.StatusNoContent {
		t.Fatalf("pay: %d", status)
	}
	if _, err := m.db.Exec(t.Context(), `UPDATE sales SET paid_at = $2::timestamp AT TIME ZONE 'America/Mexico_City' WHERE payment_id = $1`,
		payment.PaymentID, mexicoCity); err != nil {
		t.Fatal(err)
	}
}

func TestTheDayCountsWhatWasPaidThatDayInMexico(t *testing.T) {
	m := newModule(t)
	install, other := uuid.New(), uuid.New()
	coca := m.addProduct(t, install, `{"name":"Coca","price_cents":2200}`)
	jamon := m.addProduct(t, install, `{"name":"Jamón","price_cents":18000,"kind":"weight"}`)
	receiver := m.receiver(t)

	m.paidAt(t, receiver, m.sell(t, install, `[{"product_id":"`+coca.String()+`","quantity":2},{"amount_cents":500}]`), "2026-12-10 09:15")
	m.paidAt(t, receiver, m.sell(t, install, `[{"product_id":"`+jamon.String()+`","grams":250},{"product_id":"`+coca.String()+`","quantity":1}]`), "2026-12-10 09:50")
	m.paidAt(t, receiver, m.sell(t, install, `[{"amount_cents":1000}]`), "2026-12-10 18:05")
	// The day before, at 23:59 in Mexico City, already the 10th in UTC.
	m.paidAt(t, receiver, m.sell(t, install, `[{"product_id":"`+coca.String()+`","quantity":9}]`), "2026-12-09 23:59")
	m.sell(t, install, `[{"product_id":"`+coca.String()+`","quantity":7}]`) // never paid
	theirs := m.addProduct(t, other, `{"name":"Ajeno","price_cents":100}`)
	m.paidAt(t, receiver, m.sell(t, other, `[{"product_id":"`+theirs.String()+`","quantity":1}]`), "2026-12-10 10:00")

	m.core.SignIn(&sale.Merchant{InstallID: install})
	day := m.day(t, "?date=2026-12-10")
	// 4400 + 500, 4500 + 2200, 1000.
	if day.Date != "2026-12-10" || day.Sales != 3 || day.TotalCents != 12600 || day.AverageCents != 4200 {
		t.Errorf("totals: %+v", day)
	}
	want := []caja.TopProduct{
		{Name: "Coca", Kind: "unit", Quantity: 3, TotalCents: 6600},
		{Name: "Jamón", Kind: "weight", Grams: 250, TotalCents: 4500},
		{Name: "Varios", Kind: "free", Quantity: 2, TotalCents: 1500},
	}
	if len(day.Top) != len(want) {
		t.Fatalf("top: %+v", day.Top)
	}
	for i := range want {
		if day.Top[i] != want[i] {
			t.Errorf("top %d: %+v, want %+v", i, day.Top[i], want[i])
		}
	}
	wantHours := []caja.HourSales{{Hour: 9, Sales: 2, TotalCents: 11600}, {Hour: 18, Sales: 1, TotalCents: 1000}}
	if len(day.Hours) != 2 || day.Hours[0] != wantHours[0] || day.Hours[1] != wantHours[1] {
		t.Errorf("hours: %+v", day.Hours)
	}

	if before := m.day(t, "?date=2026-12-09"); before.Sales != 1 || before.TotalCents != 19800 {
		t.Errorf("the 9th: %+v", before)
	}
	if empty := m.day(t, "?date=2026-12-11"); empty.Sales != 0 || len(empty.Top) != 0 || len(empty.Hours) != 0 || empty.AverageCents != 0 {
		t.Errorf("a day without sales: %+v", empty)
	}
	if today := m.day(t, ""); today.Date != today.Today || today.Date == "" {
		t.Errorf("without a date it is today in Mexico: %+v", today)
	}
	if w := m.do("GET", "/settings/day?date=10/12/2026", ""); w.Code != http.StatusBadRequest {
		t.Errorf("a date that is not one: %d", w.Code)
	}
	m.core.SignIn(nil)
	if w := m.do("GET", "/settings/day", ""); w.Code != http.StatusUnauthorized {
		t.Errorf("without a pass: %d", w.Code)
	}
}
