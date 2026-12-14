// Package caja lets the counter build a bill from the merchant's products and proposes it to SALE.
package caja

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"modulo/kit/sale"
)

const (
	maxNameLength   = 40
	maxPriceCents   = 1_000_000
	maxProductCount = 2_000
)

var (
	ErrInvalidProduct = errors.New("invalid product")
	ErrNotFound       = errors.New("product not found")
	ErrTooMany        = errors.New("too many products")
)

type Service struct {
	db      *pgxpool.Pool
	sale    *sale.Client
	origins sale.Origins
	log     *slog.Logger
}

func New(db *pgxpool.Pool, client *sale.Client, origins sale.Origins, log *slog.Logger) *Service {
	return &Service{db: db, sale: client, origins: origins, log: log}
}

type Product struct {
	ID         uuid.UUID `json:"id"`
	Name       string    `json:"name"`
	PriceCents int64     `json:"price_cents"`
	Favorite   bool      `json:"favorite"`
	Kind       string    `json:"kind"`
}

const (
	byUnit   = "unit"
	byWeight = "weight"
)

// Products are the ones on sale, favorites first.
func (s *Service) Products(ctx context.Context, install uuid.UUID) ([]Product, error) {
	rows, _ := s.db.Query(ctx, `
		SELECT id, name, price_cents, favorite, kind FROM products
		WHERE install_id = $1 AND active ORDER BY favorite DESC, name`, install)
	products, err := pgx.CollectRows(rows, pgx.RowToStructByName[Product])
	if err != nil {
		return nil, fmt.Errorf("read products: %w", err)
	}
	return products, nil
}

func (s *Service) AddProduct(ctx context.Context, install uuid.UUID, p Product) (uuid.UUID, error) {
	p, err := validProduct(p)
	if err != nil {
		return uuid.Nil, err
	}
	var id uuid.UUID
	err = s.db.QueryRow(ctx, `
		INSERT INTO products (install_id, name, price_cents, favorite, kind)
		SELECT $1, $2, $3, $4, $5 WHERE (SELECT count(*) FROM products WHERE install_id = $1 AND active) < $6
		RETURNING id`, install, p.Name, p.PriceCents, p.Favorite, p.Kind, maxProductCount).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, ErrTooMany
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("add product: %w", err)
	}
	return id, nil
}

func (s *Service) UpdateProduct(ctx context.Context, install uuid.UUID, p Product) error {
	p, err := validProduct(p)
	if err != nil {
		return err
	}
	tag, err := s.db.Exec(ctx, `
		UPDATE products SET name = $3, price_cents = $4, favorite = $5, kind = $6
		WHERE id = $1 AND install_id = $2 AND active`, p.ID, install, p.Name, p.PriceCents, p.Favorite, p.Kind)
	if err != nil {
		return fmt.Errorf("update product: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// RemoveProduct keeps the row: past sales copy what they sold, but a removed product is never offered again.
func (s *Service) RemoveProduct(ctx context.Context, install, id uuid.UUID) error {
	tag, err := s.db.Exec(ctx, `UPDATE products SET active = false WHERE id = $1 AND install_id = $2 AND active`, id, install)
	if err != nil {
		return fmt.Errorf("remove product: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func validProduct(p Product) (Product, error) {
	p.Name = strings.TrimSpace(p.Name)
	if p.Kind == "" {
		p.Kind = byUnit
	}
	if (p.Kind != byUnit && p.Kind != byWeight) || p.Name == "" || utf8.RuneCountInString(p.Name) > maxNameLength || p.PriceCents < 1 || p.PriceCents > maxPriceCents {
		return p, ErrInvalidProduct
	}
	return p, nil
}
