package caja

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var ErrInvalidPeriod = errors.New("invalid period")

// periods are the windows the owner picks from: a week, a month, a season.
var periods = map[int]bool{7: true, 30: true, 90: true}

const defaultPeriod = 7

// Insights looks back over the last days, today included, and at the same number of days before.
type Insights struct {
	Days     int        `json:"days"`
	Current  Totals     `json:"current"`
	Previous Totals     `json:"previous"`
	Daily    []DaySales `json:"daily"`
	// Heat has only the weekday and hour pairs that sold, Monday 1 to Sunday 7.
	Heat []WeekHourSales `json:"heat"`
	// Runout lists the counted products that sold lately, the first to run out first.
	Runout []Runout `json:"runout"`
}

// Runout is how long a product lasts at its pace of the last four weeks, in pieces or grams like its stock.
type Runout struct {
	ProductID uuid.UUID `json:"product_id"`
	Name      string    `json:"name"`
	Kind      string    `json:"kind"`
	Stock     int64     `json:"stock"`
	PerDay    float64   `json:"per_day"`
	DaysLeft  float64   `json:"days_left"`
	// Restock is what covers a week at that pace: whole pieces, or grams rounded up to 100.
	Restock int64 `json:"restock"`
}

const (
	paceDays    = 28
	restockDays = 7
	maxRunout   = 20
	gramsStep   = 100
)

// Totals counts paid bills by what each one added up to. Profit counts only lines that had a cost,
// and CostedCents says how much of the sales that was.
type Totals struct {
	Sales        int64 `json:"sales"`
	TotalCents   int64 `json:"total_cents"`
	AverageCents int64 `json:"average_cents"`
	ProfitCents  int64 `json:"profit_cents"`
	CostedCents  int64 `json:"costed_cents"`
}

// WeekHourSales is one hour of one weekday, added up over the period.
type WeekHourSales struct {
	Weekday    int   `json:"weekday"`
	Hour       int   `json:"hour"`
	Sales      int64 `json:"sales"`
	TotalCents int64 `json:"total_cents"`
}

type DaySales struct {
	Date       string `json:"date"`
	Sales      int64  `json:"sales"`
	TotalCents int64  `json:"total_cents"`
}

// paidBetween picks one store's paid sales from the first date's midnight to the end of the last, in the stores' time.
const paidBetween = `
	SELECT * FROM sales WHERE install_id = $1
		AND paid_at >= ($2::date)::timestamp AT TIME ZONE '` + storeTime + `'
		AND paid_at < ($3::date + 1)::timestamp AT TIME ZONE '` + storeTime + `'`

// ParsePeriod reads the days asked for; none means a week.
func ParsePeriod(text string) (int, error) {
	if text == "" {
		return defaultPeriod, nil
	}
	days, err := strconv.Atoi(text)
	if err != nil || !periods[days] {
		return 0, ErrInvalidPeriod
	}
	return days, nil
}

func (s *Service) Insights(ctx context.Context, install uuid.UUID, days int) (Insights, error) {
	if !periods[days] {
		return Insights{}, ErrInvalidPeriod
	}
	report := Insights{Days: days}
	// The database knows the stores' time zone, so the server image needs no time zone files.
	var from, to, before, beforeEnd, paceFrom string
	err := s.db.QueryRow(ctx, `
		SELECT (today - $1::int + 1)::text, today::text, (today - 2 * $1::int + 1)::text, (today - $1::int)::text,
			(today - $2::int + 1)::text
		FROM (SELECT (now() AT TIME ZONE '`+storeTime+`')::date AS today) t`, days, paceDays).
		Scan(&from, &to, &before, &beforeEnd, &paceFrom)
	if err != nil {
		return Insights{}, fmt.Errorf("read the period: %w", err)
	}
	if report.Current, err = s.totals(ctx, install, from, to); err != nil {
		return Insights{}, err
	}
	if report.Previous, err = s.totals(ctx, install, before, beforeEnd); err != nil {
		return Insights{}, err
	}
	if report.Daily, err = s.daily(ctx, install, from, to); err != nil {
		return Insights{}, err
	}
	if report.Heat, err = s.heat(ctx, install, from, to); err != nil {
		return Insights{}, err
	}
	if report.Runout, err = s.runout(ctx, install, paceFrom, to); err != nil {
		return Insights{}, err
	}
	return report, nil
}

func (s *Service) totals(ctx context.Context, install uuid.UUID, from, to string) (Totals, error) {
	var t Totals
	err := s.db.QueryRow(ctx, `
		WITH paid AS (`+paidBetween+`)
		SELECT (SELECT count(*) FROM paid), (SELECT coalesce(sum(total_cents), 0)::bigint FROM paid),
			coalesce(sum((l->>'total_cents')::bigint - (l->>'cost_cents')::bigint), 0)::bigint,
			coalesce(sum((l->>'total_cents')::bigint), 0)::bigint
		FROM paid, jsonb_array_elements(paid.lines) l WHERE l ? 'cost_cents'`,
		install, from, to).Scan(&t.Sales, &t.TotalCents, &t.ProfitCents, &t.CostedCents)
	if err != nil {
		return Totals{}, fmt.Errorf("sum the period: %w", err)
	}
	if t.Sales > 0 {
		t.AverageCents = roundDiv(t.TotalCents, t.Sales)
	}
	return t, nil
}

// daily has every day of the period, with zeros for the days nothing was paid.
func (s *Service) daily(ctx context.Context, install uuid.UUID, from, to string) ([]DaySales, error) {
	rows, _ := s.db.Query(ctx, `
		WITH paid AS (`+paidBetween+`),
		by_day AS (
			SELECT (paid_at AT TIME ZONE '`+storeTime+`')::date AS day, count(*) AS sales, sum(total_cents)::bigint AS total_cents
			FROM paid GROUP BY 1)
		SELECT d::date::text AS date, coalesce(by_day.sales, 0) AS sales, coalesce(by_day.total_cents, 0) AS total_cents
		FROM generate_series($2::date, $3::date, '1 day') d LEFT JOIN by_day ON by_day.day = d::date
		ORDER BY d`, install, from, to)
	days, err := pgx.CollectRows(rows, pgx.RowToStructByName[DaySales])
	if err != nil {
		return nil, fmt.Errorf("read the days: %w", err)
	}
	return days, nil
}

func (s *Service) heat(ctx context.Context, install uuid.UUID, from, to string) ([]WeekHourSales, error) {
	rows, _ := s.db.Query(ctx, `
		WITH paid AS (`+paidBetween+`),
		local AS (SELECT paid_at AT TIME ZONE '`+storeTime+`' AS at, total_cents FROM paid)
		SELECT extract(isodow FROM at)::int AS weekday, extract(hour FROM at)::int AS hour,
			count(*) AS sales, sum(total_cents)::bigint AS total_cents
		FROM local GROUP BY 1, 2 ORDER BY 1, 2`, install, from, to)
	hours, err := pgx.CollectRows(rows, pgx.RowToStructByName[WeekHourSales])
	if err != nil {
		return nil, fmt.Errorf("read the hours: %w", err)
	}
	return hours, nil
}

func (s *Service) runout(ctx context.Context, install uuid.UUID, from, to string) ([]Runout, error) {
	rows, _ := s.db.Query(ctx, `
		WITH paid AS (`+paidBetween+`),
		sold AS (
			SELECT (l->>'product_id')::uuid AS id, l->>'kind' AS kind,
				sum(CASE WHEN l->>'kind' = 'weight' THEN (l->>'grams')::bigint ELSE (l->>'quantity')::bigint END)::bigint AS sold
			FROM paid, jsonb_array_elements(paid.lines) l WHERE l->>'kind' IN ('unit', 'weight') GROUP BY 1, 2)
		SELECT p.id, p.name, p.kind, p.stock, sold.sold FROM products p JOIN sold ON sold.id = p.id AND sold.kind = p.kind
		WHERE p.install_id = $1 AND p.active AND p.stock IS NOT NULL`,
		install, from, to)
	type counted struct {
		ID    uuid.UUID
		Name  string
		Kind  string
		Stock int64
		Sold  int64
	}
	products, err := pgx.CollectRows(rows, pgx.RowToStructByPos[counted])
	if err != nil {
		return nil, fmt.Errorf("read the pace: %w", err)
	}
	list := make([]Runout, 0, len(products))
	for _, p := range products {
		list = append(list, Runout{
			ProductID: p.ID, Name: p.Name, Kind: p.Kind, Stock: p.Stock,
			PerDay:   roundTo(float64(p.Sold)/paceDays, 100),
			DaysLeft: roundTo(max(0, float64(p.Stock)*paceDays/float64(p.Sold)), 10),
			Restock:  restock(p.Kind, p.Stock, p.Sold),
		})
	}
	slices.SortFunc(list, func(a, b Runout) int {
		return cmp.Or(cmp.Compare(a.DaysLeft, b.DaysLeft), cmp.Compare(a.Name, b.Name))
	})
	return list[:min(len(list), maxRunout)], nil
}

// restock is what is missing to cover a week, in whole units of what sold in four weeks: sold/4 per week.
func restock(kind string, stock, sold int64) int64 {
	missing := sold*restockDays - stock*paceDays // in 28ths of a piece or gram
	if missing <= 0 {
		return 0
	}
	if kind == byWeight {
		return ceilDiv(missing, paceDays*gramsStep) * gramsStep
	}
	return ceilDiv(missing, paceDays)
}

func ceilDiv(a, b int64) int64 { return (a + b - 1) / b }

func roundTo(x, per float64) float64 { return math.Round(x*per) / per }
