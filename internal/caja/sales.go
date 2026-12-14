package caja

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"modulo/kit/sale"
)

const (
	maxLines      = 50
	maxQuantity   = 999
	maxTotalCents = 5_000_000
	maxConcept    = 40
)

var (
	ErrInvalidSale = errors.New("invalid sale")
	// ErrCatalogChanged means a product in the bill is no longer on sale: the register must reload.
	ErrCatalogChanged = errors.New("catalog changed")
)

// Line is what the counter picked; the price always comes from the catalog.
type Line struct {
	ProductID uuid.UUID `json:"product_id"`
	Quantity  int64     `json:"quantity"`
}

// soldLine is the copy kept with the sale.
type soldLine struct {
	ProductID  uuid.UUID `json:"product_id"`
	Name       string    `json:"name"`
	PriceCents int64     `json:"price_cents"`
	Quantity   int64     `json:"quantity"`
	TotalCents int64     `json:"total_cents"`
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
		if line.Quantity < 1 || line.Quantity > maxQuantity {
			return nil, ErrInvalidSale
		}
		p, ok := byID[line.ProductID]
		if !ok {
			return nil, ErrCatalogChanged
		}
		b = append(b, soldLine{ProductID: p.ID, Name: p.Name, PriceCents: p.PriceCents, Quantity: line.Quantity, TotalCents: p.PriceCents * line.Quantity})
	}
	if b.total() > maxTotalCents {
		return nil, ErrInvalidSale
	}
	return b, nil
}

// productsByID reads only the products in the bill that are still on sale.
func (s *Service) productsByID(ctx context.Context, install uuid.UUID, lines []Line) (map[uuid.UUID]Product, error) {
	ids := make([]uuid.UUID, len(lines))
	for i, line := range lines {
		ids[i] = line.ProductID
	}
	rows, _ := s.db.Query(ctx, `
		SELECT id, name, price_cents, favorite FROM products
		WHERE install_id = $1 AND active AND id = ANY($2)`, install, ids)
	products, err := pgx.CollectRows(rows, pgx.RowToStructByName[Product])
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
		parts[i] = fmt.Sprintf("%d %s", line.Quantity, line.Name)
	}
	runes := []rune(strings.Join(parts, ", "))
	if len(runes) <= maxConcept {
		return string(runes)
	}
	return string(runes[:maxConcept-1]) + "…"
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
	}
	return nil
}
