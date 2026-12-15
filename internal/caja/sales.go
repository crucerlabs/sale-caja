package caja

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"modulo/kit/sale"
)

const (
	maxLines       = 50
	maxQuantity    = 999
	maxGrams       = 50_000
	maxFreeCents   = 1_000_000
	maxTotalCents  = 5_000_000
	maxConcept     = 40
	gramsPerKilo   = 1_000
	freeAmountName = "Varios"
)

var (
	ErrInvalidSale = errors.New("invalid sale")
	// ErrCatalogChanged means a product in the bill is no longer on sale: the register must reload.
	ErrCatalogChanged = errors.New("catalog changed")
)

// Line is what the counter picked; the price always comes from the catalog.
// By piece it has Quantity; by weight, Grams or AmountCents; with no ProductID it is a free amount ("Varios").
type Line struct {
	ProductID   uuid.UUID `json:"product_id"`
	Quantity    int64     `json:"quantity"`
	Grams       int64     `json:"grams"`
	AmountCents int64     `json:"amount_cents"`
}

// soldLine is the copy kept with the sale. Grams are kept even when sold in pesos: the stock counts them.
type soldLine struct {
	ProductID  uuid.UUID `json:"product_id"`
	Name       string    `json:"name"`
	Kind       string    `json:"kind"`
	PriceCents int64     `json:"price_cents"`
	Quantity   int64     `json:"quantity"`
	Grams      int64     `json:"grams"`
	TotalCents int64     `json:"total_cents"`
	// CostCents is what the line cost the owner at the time; absent when the product had no cost.
	CostCents *int64 `json:"cost_cents,omitempty"`
}

type bill []soldLine

// Sell proposes the bill to SALE with today's prices and saves it once SALE accepted the pass.
func (s *Service) Sell(ctx context.Context, pass string, install uuid.UUID, lines []Line) (proposalID string, err error) {
	b, err := s.price(ctx, install, lines)
	if err != nil {
		return "", err
	}
	id := uuid.New()
	proposalID, err = s.sale.Propose(ctx, sale.Proposal{
		SessionToken: pass, InstallID: install, AmountCents: b.total(), Concept: b.concept(),
		Metadata: map[string]string{"sale_id": id.String()},
	})
	if err != nil {
		return "", err
	}
	if _, err := s.db.Exec(ctx, `INSERT INTO sales (id, install_id, lines, total_cents) VALUES ($1, $2, $3, $4)`,
		id, install, b, b.total()); err != nil {
		return "", fmt.Errorf("save sale: %w", err)
	}
	return proposalID, nil
}

func (s *Service) price(ctx context.Context, install uuid.UUID, lines []Line) (bill, error) {
	if len(lines) == 0 || len(lines) > maxLines {
		return nil, ErrInvalidSale
	}
	byID, err := s.productsByID(ctx, install, lines)
	if err != nil {
		return nil, err
	}
	b := make(bill, 0, len(lines))
	for _, line := range lines {
		sold, err := priceLine(line, byID)
		if err != nil {
			return nil, err
		}
		b = append(b, sold)
	}
	if b.total() > maxTotalCents {
		return nil, ErrInvalidSale
	}
	return b, nil
}

func priceLine(line Line, byID map[uuid.UUID]Product) (soldLine, error) {
	if line.ProductID == uuid.Nil {
		return freeAmount(line)
	}
	p, ok := byID[line.ProductID]
	if !ok {
		return soldLine{}, ErrCatalogChanged
	}
	// The register sends lines shaped by its catalog: another shape means the owner changed how it is sold.
	weighed := line.Grams != 0 || line.AmountCents != 0
	if (p.Kind == byWeight && line.Quantity != 0) || (p.Kind == byUnit && weighed) {
		return soldLine{}, ErrCatalogChanged
	}
	sold := soldLine{ProductID: p.ID, Name: p.Name, Kind: p.Kind, PriceCents: p.PriceCents}
	var err error
	if p.Kind == byWeight {
		sold, err = byWeightLine(sold, line)
	} else {
		sold, err = byUnitLine(sold, line)
	}
	if err != nil || p.CostCents == nil {
		return sold, err
	}
	sold.CostCents = new(lineCost(*p.CostCents, sold))
	return sold, nil
}

// lineCost prices the line at the product's cost; both are bounded, so it cannot overflow.
func lineCost(cost int64, sold soldLine) int64 {
	if sold.Kind == byWeight {
		return roundDiv(cost*sold.Grams, gramsPerKilo)
	}
	return cost * sold.Quantity
}

func byUnitLine(sold soldLine, line Line) (soldLine, error) {
	if line.Quantity < 1 || line.Quantity > maxQuantity {
		return soldLine{}, ErrInvalidSale
	}
	sold.Quantity, sold.TotalCents = line.Quantity, sold.PriceCents*line.Quantity
	return sold, nil
}

// byWeightLine takes grams or pesos, never both: pesos are charged exactly and grams computed for the stock.
// Both are bounded before multiplying, so nothing a request sends can overflow.
func byWeightLine(sold soldLine, line Line) (soldLine, error) {
	switch {
	case (line.Grams == 0) == (line.AmountCents == 0):
		return soldLine{}, ErrInvalidSale
	case line.Grams != 0:
		if line.Grams < 1 || line.Grams > maxGrams {
			return soldLine{}, ErrInvalidSale
		}
		sold.Grams, sold.TotalCents = line.Grams, roundDiv(sold.PriceCents*line.Grams, gramsPerKilo)
	default:
		if line.AmountCents < 1 || line.AmountCents > maxTotalCents {
			return soldLine{}, ErrInvalidSale
		}
		sold.Grams, sold.TotalCents = roundDiv(line.AmountCents*gramsPerKilo, sold.PriceCents), line.AmountCents
	}
	if sold.Grams < 1 || sold.Grams > maxGrams || sold.TotalCents < 1 {
		return soldLine{}, ErrInvalidSale
	}
	return sold, nil
}

func freeAmount(line Line) (soldLine, error) {
	if line.Quantity != 0 || line.Grams != 0 || line.AmountCents < 1 || line.AmountCents > maxFreeCents {
		return soldLine{}, ErrInvalidSale
	}
	return soldLine{Name: freeAmountName, TotalCents: line.AmountCents}, nil
}

// roundDiv divides positive numbers, rounding to the nearest.
func roundDiv(n, d int64) int64 { return (n + d/2) / d }

// productsByID reads only the products in the bill that are still on sale.
func (s *Service) productsByID(ctx context.Context, install uuid.UUID, lines []Line) (map[uuid.UUID]Product, error) {
	ids := make([]uuid.UUID, len(lines))
	for i, line := range lines {
		ids[i] = line.ProductID
	}
	rows, _ := s.db.Query(ctx, `
		SELECT id, name, price_cents, favorite, kind, cost_cents FROM products
		WHERE install_id = $1 AND active AND id = ANY($2)`, install, ids)
	products, err := pgx.CollectRows(rows, pgx.RowToStructByNameLax[Product])
	if err != nil {
		return nil, fmt.Errorf("read the bill's products: %w", err)
	}
	byID := make(map[uuid.UUID]Product, len(products))
	for _, p := range products {
		byID[p.ID] = p
	}
	return byID, nil
}

func (b bill) total() int64 {
	var total int64
	for _, line := range b {
		total += line.TotalCents
	}
	return total
}

func (b bill) concept() string {
	parts := make([]string, len(b))
	for i, line := range b {
		parts[i] = line.label()
	}
	runes := []rune(strings.Join(parts, ", "))
	if len(runes) <= maxConcept {
		return string(runes)
	}
	return string(runes[:maxConcept-1]) + "…"
}

func (l soldLine) label() string {
	switch {
	case l.ProductID == uuid.Nil:
		return l.Name
	case l.Kind == byWeight && l.Grams >= gramsPerKilo:
		kilos := strconv.FormatFloat(float64(l.Grams)/gramsPerKilo, 'f', -1, 64)
		return kilos + " kg " + l.Name
	case l.Kind == byWeight:
		return fmt.Sprintf("%d g %s", l.Grams, l.Name)
	default:
		return fmt.Sprintf("%d %s", l.Quantity, l.Name)
	}
}

// MarkPaid ignores payments that did not come from a sale of this module.
func (s *Service) MarkPaid(ctx context.Context, tx pgx.Tx, paid sale.Payment) error {
	id, err := uuid.Parse(paid.Metadata["sale_id"])
	if err != nil {
		return nil
	}
	tag, err := tx.Exec(ctx, `UPDATE sales SET payment_id = $3, paid_at = $4 WHERE id = $1 AND install_id = $2 AND payment_id IS NULL`,
		id, paid.InstallID, paid.PaymentID, paid.PaidAt)
	if err != nil {
		return fmt.Errorf("mark sale paid: %w", err)
	}
	if tag.RowsAffected() == 0 {
		s.log.Error("payment for an unknown or already paid sale", "sale", id, "payment", paid.PaymentID)
		return nil
	}
	return takeFromStock(ctx, tx, id, paid.InstallID)
}

// takeFromStock runs once per sale, in the payment's transaction: pieces or grams, only where the product
// is still sold the same way and the owner counts it. Selling past zero is allowed and shows as negative.
func takeFromStock(ctx context.Context, tx pgx.Tx, saleID, install uuid.UUID) error {
	_, err := tx.Exec(ctx, `
		UPDATE products p SET stock = p.stock - sold.amount
		FROM (
			SELECT (l->>'product_id')::uuid AS id, l->>'kind' AS kind,
				sum(CASE l->>'kind' WHEN 'weight' THEN (l->>'grams')::bigint ELSE (l->>'quantity')::bigint END) AS amount
			FROM sales, jsonb_array_elements(sales.lines) l
			WHERE sales.id = $1 AND sales.install_id = $2 AND l->>'kind' IN ('unit', 'weight')
			GROUP BY 1, 2
		) sold
		WHERE p.id = sold.id AND p.kind = sold.kind AND p.install_id = $2 AND p.stock IS NOT NULL`, saleID, install)
	if err != nil {
		return fmt.Errorf("take from stock: %w", err)
	}
	return nil
}
