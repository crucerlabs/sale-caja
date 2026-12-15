package caja

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// storeTime is where the stores are: a day starts at midnight there. The database knows the zone,
// so the server image needs no time zone files.
const storeTime = "America/Mexico_City"

// topCount keeps the best sellers to what fits on a phone.
const topCount = 10

var ErrInvalidDate = errors.New("invalid date")

// DayReport sums the bills paid in one day. It counts what each bill added up to, not what SALE
// charged: a test account charges $0.01 whatever the bill.
type DayReport struct {
	Date         string       `json:"date"`
	Today        string       `json:"today"`
	Sales        int64        `json:"sales"`
	TotalCents   int64        `json:"total_cents"`
	AverageCents int64        `json:"average_cents"`
	Top          []TopProduct `json:"top"`
	Hours        []HourSales  `json:"hours"`
}

// TopProduct is one product's day: pieces, grams, or for "Varios" how many times it was used.
type TopProduct struct {
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	Quantity   int64  `json:"quantity"`
	Grams      int64  `json:"grams"`
	TotalCents int64  `json:"total_cents"`
}

type HourSales struct {
	Hour       int   `json:"hour"`
	Sales      int64 `json:"sales"`
	TotalCents int64 `json:"total_cents"`
}

// paidThatDay picks one store's paid sales between the day's two midnights in the store's time.
const paidThatDay = `
	SELECT * FROM sales WHERE install_id = $1
		AND paid_at >= ($2::date)::timestamp AT TIME ZONE '` + storeTime + `'
		AND paid_at < ($2::date + 1)::timestamp AT TIME ZONE '` + storeTime + `'`

// Day reports date, as YYYY-MM-DD; an empty date is today in the stores' time.
func (s *Service) Day(ctx context.Context, install uuid.UUID, date string) (DayReport, error) {
	if date != "" {
		if _, err := time.Parse(time.DateOnly, date); err != nil {
			return DayReport{}, ErrInvalidDate
		}
	}
	report := DayReport{Top: []TopProduct{}, Hours: []HourSales{}}
	err := s.db.QueryRow(ctx, `SELECT (now() AT TIME ZONE '`+storeTime+`')::date::text`).Scan(&report.Today)
	if err != nil {
		return DayReport{}, fmt.Errorf("read today: %w", err)
	}
	report.Date = report.Today
	if date != "" {
		report.Date = date
	}
	if err := s.db.QueryRow(ctx, `SELECT count(*), coalesce(sum(total_cents), 0)::bigint FROM (`+paidThatDay+`) day`,
		install, report.Date).Scan(&report.Sales, &report.TotalCents); err != nil {
		return DayReport{}, fmt.Errorf("sum day: %w", err)
	}
	if report.Sales == 0 {
		return report, nil
	}
	report.AverageCents = roundDiv(report.TotalCents, report.Sales)
	if report.Top, err = s.topProducts(ctx, install, report.Date); err != nil {
		return DayReport{}, err
	}
	if report.Hours, err = s.hours(ctx, install, report.Date); err != nil {
		return DayReport{}, err
	}
	return report, nil
}

// topProducts groups lines by product and how it was sold, with the name it had when last sold.
func (s *Service) topProducts(ctx context.Context, install uuid.UUID, date string) ([]TopProduct, error) {
	rows, _ := s.db.Query(ctx, `
		SELECT (array_agg(l->>'name' ORDER BY day.created_at DESC))[1] AS name,
			coalesce(nullif(l->>'kind', ''), 'free') AS kind,
			CASE WHEN l->>'kind' = 'weight' THEN 0 WHEN coalesce(l->>'kind', '') = '' THEN count(*)
				ELSE sum((l->>'quantity')::bigint) END::bigint AS quantity,
			coalesce(sum((l->>'grams')::bigint), 0)::bigint AS grams,
			sum((l->>'total_cents')::bigint)::bigint AS total_cents
		FROM (`+paidThatDay+`) day, jsonb_array_elements(day.lines) l
		GROUP BY l->>'product_id', l->>'kind'
		ORDER BY total_cents DESC, name
		LIMIT $3`, install, date, topCount)
	top, err := pgx.CollectRows(rows, pgx.RowToStructByName[TopProduct])
	if err != nil {
		return nil, fmt.Errorf("read best sellers: %w", err)
	}
	return top, nil
}

func (s *Service) hours(ctx context.Context, install uuid.UUID, date string) ([]HourSales, error) {
	rows, _ := s.db.Query(ctx, `
		SELECT extract(hour FROM paid_at AT TIME ZONE '`+storeTime+`')::int AS hour,
			count(*) AS sales, sum(total_cents)::bigint AS total_cents
		FROM (`+paidThatDay+`) day GROUP BY 1 ORDER BY 1`, install, date)
	hours, err := pgx.CollectRows(rows, pgx.RowToStructByName[HourSales])
	if err != nil {
		return nil, fmt.Errorf("read hours: %w", err)
	}
	return hours, nil
}
