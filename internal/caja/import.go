package caja

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// maxImport keeps one list to what an owner types or exports at once.
const maxImport = 500

var (
	ErrEmptyList    = errors.New("empty list")
	ErrLongList     = errors.New("list too long")
	ErrRepeatedName = errors.New("name repeated in the list")
)

// ImportError points at the product of a list that stopped it, counted from zero.
type ImportError struct {
	Index int
	Err   error
}

func (e *ImportError) Error() string { return fmt.Sprintf("product %d: %v", e.Index, e.Err) }
func (e *ImportError) Unwrap() error { return e.Err }

type Imported struct {
	Added   int      `json:"added"`
	Skipped []string `json:"skipped"`
}

// AddProducts saves a whole list or none of it. Names the store already has are skipped, never doubled.
func (s *Service) AddProducts(ctx context.Context, install uuid.UUID, products []Product) (Imported, error) {
	products, err := validList(products)
	if err != nil {
		return Imported{}, err
	}
	imported := Imported{Skipped: []string{}}
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		rows, _ := tx.Query(ctx, `SELECT lower(name) FROM products WHERE install_id = $1 AND active`, install)
		names, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return fmt.Errorf("read names: %w", err)
		}
		has := make(map[string]bool, len(names))
		for _, name := range names {
			has[name] = true
		}
		for i, p := range products {
			if has[strings.ToLower(p.Name)] {
				imported.Skipped = append(imported.Skipped, p.Name)
				continue
			}
			if _, err := insertProduct(ctx, tx, install, p); err != nil {
				return &ImportError{Index: i, Err: err}
			}
			imported.Added++
		}
		return nil
	})
	var failed *ImportError
	if errors.As(err, &failed) && errors.Is(failed.Err, ErrTooMany) {
		return Imported{}, ErrTooMany
	}
	return imported, err
}

func validList(products []Product) ([]Product, error) {
	switch {
	case len(products) == 0:
		return nil, ErrEmptyList
	case len(products) > maxImport:
		return nil, ErrLongList
	}
	names, codes := map[string]bool{}, map[string]bool{}
	for i, p := range products {
		p, err := validProduct(p)
		if err != nil {
			return nil, &ImportError{Index: i, Err: err}
		}
		if names[strings.ToLower(p.Name)] {
			return nil, &ImportError{Index: i, Err: ErrRepeatedName}
		}
		if p.Barcode != "" && codes[p.Barcode] {
			return nil, &ImportError{Index: i, Err: ErrBarcodeTaken}
		}
		names[strings.ToLower(p.Name)], codes[p.Barcode] = true, true
		products[i] = p
	}
	return products, nil
}

// ListProblem is a list the owner has to fix, said the way they will read it.
type ListProblem string

func (p ListProblem) Error() string { return string(p) }

var columnNames = map[string]string{
	"nombre": "name", "producto": "name",
	"precio": "price",
	"forma":  "kind", "venta": "kind", "unidad": "kind", "tipo": "kind",
	"código": "barcode", "codigo": "barcode", "código de barras": "barcode", "codigo de barras": "barcode",
	"existencias": "stock", "cantidad": "stock", "inventario": "stock",
	"costo": "cost", "cuesta": "cost", "te cuesta": "cost", "costo unitario": "cost",
}

// ReadList reads what a spreadsheet exports: comma, semicolon or tab, with or without a header.
// It returns the products and, for each one, its line in the file.
func ReadList(text string) ([]Product, []int, error) {
	text = strings.TrimPrefix(text, "\ufeff")
	reader := csv.NewReader(strings.NewReader(text))
	reader.Comma = separator(text)
	reader.FieldsPerRecord, reader.LazyQuotes, reader.TrimLeadingSpace = -1, true, true

	columns := []string{"name", "price", "kind", "barcode", "stock"}
	var products []Product
	var lines []int
	seen := false
	for {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, nil, ListProblem("No pudimos leer el archivo. Guárdalo como CSV desde tu hoja de cálculo.")
		}
		if blank(record) {
			continue
		}
		line, _ := reader.FieldPos(0)
		first := !seen
		seen = true
		if first && isHeader(record) {
			if columns, err = headerColumns(record); err != nil {
				return nil, nil, err
			}
			continue
		}
		if len(products) == maxImport {
			return nil, nil, ErrLongList
		}
		p, problem := readProduct(columns, record)
		if problem != "" {
			return nil, nil, ListProblem(fmt.Sprintf("Renglón %d: %s.", line, problem))
		}
		products, lines = append(products, p), append(lines, line)
	}
	if len(products) == 0 {
		return nil, nil, ErrEmptyList
	}
	return products, lines, nil
}

func separator(text string) rune {
	first, _, _ := strings.Cut(text, "\n")
	best, most := ',', strings.Count(first, ",")
	for _, comma := range []rune{';', '\t'} {
		if n := strings.Count(first, string(comma)); n > most {
			best, most = comma, n
		}
	}
	return best
}

func blank(record []string) bool {
	for _, cell := range record {
		if strings.TrimSpace(cell) != "" {
			return false
		}
	}
	return true
}

// isHeader: a first row whose second cell is no price names the columns.
func isHeader(record []string) bool {
	if len(record) < 2 {
		return true
	}
	_, ok := parsePesos(record[1])
	return !ok
}

func headerColumns(record []string) ([]string, error) {
	columns := make([]string, len(record))
	found := map[string]bool{}
	for i, cell := range record {
		columns[i] = columnNames[strings.ToLower(strings.TrimSpace(cell))]
		found[columns[i]] = true
	}
	if !found["name"] || !found["price"] {
		return nil, ListProblem("Tu lista necesita las columnas nombre y precio.")
	}
	return columns, nil
}

// readProduct returns what is wrong with the row, if anything, for the owner to fix.
func readProduct(columns, record []string) (Product, string) {
	cells := map[string]string{}
	for i, cell := range record {
		if i < len(columns) && columns[i] != "" {
			cells[columns[i]] = strings.TrimSpace(cell)
		}
	}
	p := Product{Name: cells["name"], Barcode: cells["barcode"]}
	if p.Name == "" {
		return p, "falta el nombre"
	}
	var ok bool
	if p.PriceCents, ok = parsePesos(cells["price"]); !ok {
		return p, "el precio debe ser un número, como 22.50"
	}
	if p.Kind, ok = kinds[strings.ToLower(cells["kind"])]; !ok {
		return p, "la forma de venta es pieza o kilo"
	}
	if p.Barcode != "" && !barcodePattern.MatchString(p.Barcode) {
		return p, "el código de barras lleva de 8 a 14 números"
	}
	if cells["cost"] != "" {
		cost, ok := parsePesos(cells["cost"])
		if !ok || cost < 1 {
			return p, "el costo debe ser un número, como 15.50"
		}
		p.CostCents = &cost
	}
	if cells["stock"] != "" {
		stock, ok := parseStock(cells["stock"], p.Kind)
		if !ok {
			return p, "las existencias van en piezas enteras o en kilos, sin negativos"
		}
		p.Stock = &stock
	}
	return p, ""
}

var kinds = map[string]string{
	"": byUnit, "pieza": byUnit, "piezas": byUnit, "pz": byUnit, "pza": byUnit, "unidad": byUnit, "por pieza": byUnit,
	"kilo": byWeight, "kilos": byWeight, "kg": byWeight, "granel": byWeight, "peso": byWeight, "por kilo": byWeight,
}

var (
	pesosPattern = regexp.MustCompile(`^([0-9]{1,7})(?:\.([0-9]{1,2}))?$`)
	kilosPattern = regexp.MustCompile(`^([0-9]{1,7})(?:\.([0-9]{1,3}))?$`)
	piecePattern = regexp.MustCompile(`^[0-9]{1,10}$`)
)

// parsePesos reads "$1,160.50" as 116050 cents: in Mexico the comma only groups thousands.
func parsePesos(text string) (int64, bool) {
	return decimal(pesosPattern, strings.NewReplacer("$", "", ",", "", " ", "").Replace(text), 2)
}

func parseStock(text, kind string) (int64, bool) {
	text = strings.ReplaceAll(text, ",", "")
	if kind == byWeight {
		return decimal(kilosPattern, text, 3)
	}
	if !piecePattern.MatchString(text) {
		return 0, false
	}
	n, err := strconv.ParseInt(text, 10, 64)
	return n, err == nil
}

// decimal reads a number with up to places decimals as whole hundredths or thousandths, without floats.
func decimal(pattern *regexp.Regexp, text string, places int) (int64, bool) {
	match := pattern.FindStringSubmatch(text)
	if match == nil {
		return 0, false
	}
	whole, _ := strconv.ParseInt(match[1], 10, 64)
	fraction, _ := strconv.ParseInt((match[2] + "000")[:places], 10, 64)
	scale := int64(1)
	for range places {
		scale *= 10
	}
	return whole*scale + fraction, true
}
