package caja_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"

	"modulo/internal/caja"
	"modulo/kit/sale"
)

func (m module) insights(t *testing.T, query string) caja.Insights {
	t.Helper()
	w := m.do("GET", "/settings/insights"+query, "")
	if w.Code != http.StatusOK {
		t.Fatalf("insights %s: %d %s", query, w.Code, w.Body)
	}
	var report caja.Insights
	if err := json.Unmarshal(w.Body.Bytes(), &report); err != nil {
		t.Fatal(err)
	}
	return report
}

// daysAgo is a date in the stores' time, counted back from today there, as the module counts it.
func (m module) daysAgo(t *testing.T, days int) string {
	t.Helper()
	var today time.Time
	if err := m.db.QueryRow(t.Context(), `SELECT (now() AT TIME ZONE 'America/Mexico_City')::date`).Scan(&today); err != nil {
		t.Fatal(err)
	}
	return today.AddDate(0, 0, -days).Format(time.DateOnly)
}

func TestInsightsCompareThePeriodWithTheOneBefore(t *testing.T) {
	m := newModule(t)
	install, other := uuid.New(), uuid.New()
	coca := m.addProduct(t, install, `{"name":"Coca","price_cents":2200,"cost_cents":1500}`)
	bolillo := m.addProduct(t, install, `{"name":"Bolillo","price_cents":300}`)
	receiver := m.receiver(t)
	cocas := func(n string) string { return `[{"product_id":"` + coca.String() + `","quantity":` + n + `}]` }

	m.paidAt(t, receiver, m.sell(t, install, cocas("2")), m.daysAgo(t, 0)+" 10:00")
	m.paidAt(t, receiver, m.sell(t, install, `[{"product_id":"`+bolillo.String()+`","quantity":4},{"amount_cents":500}]`), m.daysAgo(t, 1)+" 18:00")
	m.paidAt(t, receiver, m.sell(t, install, cocas("1")), m.daysAgo(t, 6)+" 09:00")
	m.paidAt(t, receiver, m.sell(t, install, cocas("3")), m.daysAgo(t, 7)+" 12:00")
	m.paidAt(t, receiver, m.sell(t, install, cocas("1")), m.daysAgo(t, 14)+" 12:00")
	m.sell(t, install, cocas("9")) // never paid
	theirs := m.addProduct(t, other, `{"name":"Ajeno","price_cents":100,"cost_cents":50}`)
	m.paidAt(t, receiver, m.sell(t, other, `[{"product_id":"`+theirs.String()+`","quantity":1}]`), m.daysAgo(t, 0)+" 11:00")

	m.core.SignIn(&sale.Merchant{InstallID: install})
	week := m.insights(t, "")
	// 4400 + 1700 + 2200 this week; 6600 the week before. Profit only counts lines with a cost.
	now, before := week.Current, week.Previous
	if week.Days != 7 || now.Sales != 3 || now.TotalCents != 8300 || now.AverageCents != 2767 || now.ProfitCents != 2100 || now.CostedCents != 6600 {
		t.Errorf("this week: %+v", week)
	}
	if before.Sales != 1 || before.TotalCents != 6600 || before.ProfitCents != 2100 || before.CostedCents != 6600 {
		t.Errorf("the week before: %+v", before)
	}
	if len(week.Daily) != 7 || week.Daily[0].Date != m.daysAgo(t, 6) || week.Daily[0].TotalCents != 2200 ||
		week.Daily[5].TotalCents != 1700 || week.Daily[6].Date != m.daysAgo(t, 0) || week.Daily[6].Sales != 1 || week.Daily[2].Sales != 0 {
		t.Errorf("by day: %+v", week.Daily)
	}

	month := m.insights(t, "?days=30")
	if month.Days != 30 || len(month.Daily) != 30 || month.Current.Sales != 5 || month.Current.TotalCents != 17100 || month.Previous.Sales != 0 {
		t.Errorf("this month: %+v", month.Current)
	}
	for _, days := range []string{"14", "0", "x", "-7"} {
		if w := m.do("GET", "/settings/insights?days="+days, ""); w.Code != http.StatusBadRequest {
			t.Errorf("days=%s: %d", days, w.Code)
		}
	}

	m.core.SignIn(&sale.Merchant{InstallID: other})
	if theirs := m.insights(t, ""); theirs.Current.Sales != 1 || theirs.Current.TotalCents != 100 {
		t.Errorf("another store's insights: %+v", theirs.Current)
	}
}

func TestInsightsAreOnlyForTheOwner(t *testing.T) {
	m := newModule(t)
	if w := m.do("GET", "/settings/insights", ""); w.Code == http.StatusOK {
		t.Errorf("without the owner's pass: %d", w.Code)
	}
}

func TestInsightsShowTheStrongDaysAndHours(t *testing.T) {
	m := newModule(t)
	install := uuid.New()
	coca := m.addProduct(t, install, `{"name":"Coca","price_cents":2200}`)
	receiver := m.receiver(t)
	cocas := `[{"product_id":"` + coca.String() + `","quantity":1}]`
	weekday := func(days int) int {
		date, _ := time.Parse(time.DateOnly, m.daysAgo(t, days))
		return (int(date.Weekday())+6)%7 + 1 // Monday is 1, Sunday 7
	}

	// Two sales in the same hour of the same weekday add up; 23:59 in Mexico is still that day.
	m.paidAt(t, receiver, m.sell(t, install, cocas), m.daysAgo(t, 2)+" 19:05")
	m.paidAt(t, receiver, m.sell(t, install, cocas), m.daysAgo(t, 2)+" 19:55")
	m.paidAt(t, receiver, m.sell(t, install, cocas), m.daysAgo(t, 3)+" 23:59")
	m.paidAt(t, receiver, m.sell(t, install, cocas), m.daysAgo(t, 10)+" 08:00") // the week before

	m.core.SignIn(&sale.Merchant{InstallID: install})
	heat := m.insights(t, "").Heat
	want := []caja.WeekHourSales{
		{Weekday: weekday(2), Hour: 19, Sales: 2, TotalCents: 4400},
		{Weekday: weekday(3), Hour: 23, Sales: 1, TotalCents: 2200},
	}
	if weekday(3) < weekday(2) {
		want[0], want[1] = want[1], want[0]
	}
	if len(heat) != 2 || heat[0] != want[0] || heat[1] != want[1] {
		t.Errorf("heat = %+v, want %+v", heat, want)
	}
}

func TestInsightsSayWhenEachCountedProductRunsOut(t *testing.T) {
	m := newModule(t)
	install := uuid.New()
	leche := m.addProduct(t, install, `{"name":"Leche","price_cents":2800,"stock":100}`)
	jamon := m.addProduct(t, install, `{"name":"Jamón","price_cents":18000,"kind":"weight","stock":100000}`)
	queso := m.addProduct(t, install, `{"name":"Queso","price_cents":15000,"kind":"weight","stock":100000}`)
	coca := m.addProduct(t, install, `{"name":"Coca","price_cents":2200,"stock":100}`)
	bolillo := m.addProduct(t, install, `{"name":"Bolillo","price_cents":300}`)
	receiver := m.receiver(t)
	sell := func(line, at string) { m.paidAt(t, receiver, m.sell(t, install, `[`+line+`]`), at) }
	piece := func(id uuid.UUID, n string) string {
		return `{"product_id":"` + id.String() + `","quantity":` + n + `}`
	}
	grams := func(id uuid.UUID, g string) string { return `{"product_id":"` + id.String() + `","grams":` + g + `}` }

	// Four weeks back, today included: 28 liters is one a day, 5.6 kg of ham 200 g a day.
	sell(piece(leche, "20"), m.daysAgo(t, 27)+" 10:00")
	sell(piece(leche, "8"), m.daysAgo(t, 0)+" 10:00")
	sell(grams(jamon, "5600"), m.daysAgo(t, 3)+" 10:00")
	sell(grams(queso, "2300"), m.daysAgo(t, 1)+" 10:00")
	sell(piece(leche, "50"), m.daysAgo(t, 28)+" 10:00")  // older than four weeks
	sell(piece(coca, "5"), m.daysAgo(t, 40)+" 10:00")    // counted, but nothing sold lately
	sell(piece(bolillo, "30"), m.daysAgo(t, 0)+" 11:00") // sold, but nobody counts it
	count := func(id uuid.UUID, n string) {
		if w := m.do("PUT", "/settings/products/"+id.String()+"/stock", `{"count":`+n+`}`); w.Code >= 300 {
			t.Fatalf("count: %d %s", w.Code, w.Body)
		}
	}
	count(leche, "3")
	count(jamon, "800")
	count(queso, "100")

	m.core.SignIn(&sale.Merchant{InstallID: install})
	got := m.insights(t, "?days=90").Runout // the period chosen does not change the pace
	want := []caja.Runout{
		// 2300 g in 28 days is 82 g a day: 100 g last a day; a week needs 575 g, so 475 more, ordered as 500.
		{ProductID: queso, Name: "Queso", Kind: "weight", Stock: 100, PerDay: 82.14, DaysLeft: 1.2, Restock: 500},
		{ProductID: leche, Name: "Leche", Kind: "unit", Stock: 3, PerDay: 1, DaysLeft: 3, Restock: 4},
		{ProductID: jamon, Name: "Jamón", Kind: "weight", Stock: 800, PerDay: 200, DaysLeft: 4, Restock: 600},
	}
	if len(got) != len(want) {
		t.Fatalf("runout = %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("runout[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}
