package caja

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"strconv"

	"github.com/google/uuid"

	"modulo/kit/sale"
)

//go:embed screens
var files embed.FS

var pages = template.Must(template.ParseFS(files, "screens/*.html"))

func (s *Service) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /team", s.showRegister)
	mux.HandleFunc("GET /team/products", s.listForTeam)
	mux.HandleFunc("POST /sales", s.sell)
	mux.HandleFunc("GET /settings", func(w http.ResponseWriter, _ *http.Request) {
		sale.Render(w, s.log, pages, "settings.html", s.origins.Merchant, map[string]any{"MaxNameLength": maxNameLength, "MaxPesos": maxPriceCents / 100})
	})
	mux.HandleFunc("GET /settings/products", s.sale.AsMerchant(s.log, s.listForOwner))
	mux.HandleFunc("POST /settings/products", s.sale.AsMerchant(s.log, s.addProduct))
	mux.HandleFunc("GET /settings/day", s.sale.AsMerchant(s.log, s.showDay))
	mux.HandleFunc("GET /settings/insights", s.sale.AsMerchant(s.log, s.showInsights))
	mux.HandleFunc("POST /settings/products/import", s.sale.AsMerchant(s.log, s.importList))
	mux.HandleFunc("POST /settings/products/batch", s.sale.AsMerchant(s.log, s.addMany))
	mux.HandleFunc("PUT /settings/products/{id}", s.sale.AsMerchant(s.log, s.updateProduct))
	mux.HandleFunc("DELETE /settings/products/{id}", s.sale.AsMerchant(s.log, s.removeProduct))
	mux.HandleFunc("POST /settings/products/{id}/stock", s.sale.AsMerchant(s.log, s.receiveStock))
	mux.HandleFunc("PUT /settings/products/{id}/stock", s.sale.AsMerchant(s.log, s.countStock))
	mux.HandleFunc("GET /{file}", func(w http.ResponseWriter, r *http.Request) {
		switch name := r.PathValue("file"); name {
		case "caja.css", "register.js", "settings.js", "starter.js", "common.js", "day.js", "tabs.js", "insights.js", "search.svg":
			http.ServeFileFS(w, r, files, "screens/"+name)
		default:
			http.NotFound(w, r)
		}
	})
}

func (s *Service) showRegister(w http.ResponseWriter, r *http.Request) {
	if _, err := sale.InstallID(r); err != nil {
		http.NotFound(w, r)
		return
	}
	sale.Render(w, s.log, pages, "register.html", s.origins.Team, map[string]any{
		"MaxQuantity": maxQuantity, "MaxGrams": maxGrams, "MaxFreePesos": maxFreeCents / 100,
	})
}

// listForTeam is public: the team pass only proposes, so anyone with the install_id can read it.
func (s *Service) listForTeam(w http.ResponseWriter, r *http.Request) {
	install, err := sale.InstallID(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	products, err := s.TeamProducts(r.Context(), install)
	if err != nil {
		s.fail(w, err)
		return
	}
	sale.Reply(w, http.StatusOK, map[string]any{"products": products})
}

func (s *Service) sell(w http.ResponseWriter, r *http.Request) {
	var in struct {
		InstallID uuid.UUID `json:"install_id"`
		Lines     []Line    `json:"lines"`
	}
	if !sale.ReadJSON(w, r, &in) {
		return
	}
	proposal, err := s.Sell(r.Context(), sale.Pass(r), in.InstallID, in.Lines)
	switch {
	case errors.Is(err, ErrCatalogChanged):
		sale.ReplyError(w, http.StatusConflict, "Cambiaron los productos. Revisa la cuenta y cobra otra vez.")
	case errors.Is(err, ErrInvalidSale):
		sale.ReplyError(w, http.StatusBadRequest, fmt.Sprintf("Revisa la cuenta: hasta %d renglones y %s en total.", maxLines, pesos(maxTotalCents)))
	default:
		sale.ReplyProposal(w, s.log, proposal, err)
	}
}

func (s *Service) listForOwner(w http.ResponseWriter, r *http.Request, merchant sale.Merchant) {
	products, err := s.Products(r.Context(), merchant.InstallID)
	if err != nil {
		s.fail(w, err)
		return
	}
	sale.Reply(w, http.StatusOK, map[string]any{"products": products})
}

func (s *Service) addProduct(w http.ResponseWriter, r *http.Request, merchant sale.Merchant) {
	var p Product
	if !sale.ReadJSON(w, r, &p) {
		return
	}
	id, err := s.AddProduct(r.Context(), merchant.InstallID, p)
	if err != nil {
		s.replyCatalogError(w, err)
		return
	}
	sale.Reply(w, http.StatusCreated, map[string]uuid.UUID{"id": id})
}

func (s *Service) updateProduct(w http.ResponseWriter, r *http.Request, merchant sale.Merchant) {
	var p Product
	if !sale.ReadJSON(w, r, &p) {
		return
	}
	var err error
	if p.ID, err = uuid.Parse(r.PathValue("id")); err != nil {
		s.replyCatalogError(w, ErrNotFound)
		return
	}
	s.replyCatalogError(w, s.UpdateProduct(r.Context(), merchant.InstallID, p))
}

func (s *Service) removeProduct(w http.ResponseWriter, r *http.Request, merchant sale.Merchant) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		s.replyCatalogError(w, ErrNotFound)
		return
	}
	s.replyCatalogError(w, s.RemoveProduct(r.Context(), merchant.InstallID, id))
}

func (s *Service) receiveStock(w http.ResponseWriter, r *http.Request, merchant sale.Merchant) {
	var in struct {
		Received int64 `json:"received"`
	}
	id, ok := readStockChange(w, r, &in)
	if ok {
		s.replyCatalogError(w, s.ReceiveStock(r.Context(), merchant.InstallID, id, in.Received))
	}
}

func (s *Service) countStock(w http.ResponseWriter, r *http.Request, merchant sale.Merchant) {
	var in struct {
		Count *int64 `json:"count"`
	}
	id, ok := readStockChange(w, r, &in)
	if ok {
		s.replyCatalogError(w, s.CountStock(r.Context(), merchant.InstallID, id, in.Count))
	}
}

func readStockChange(w http.ResponseWriter, r *http.Request, in any) (uuid.UUID, bool) {
	if !sale.ReadJSON(w, r, in) {
		return uuid.Nil, false
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		sale.ReplyError(w, http.StatusNotFound, notFoundText)
		return uuid.Nil, false
	}
	return id, true
}

// replyCatalogError answers a catalog change; nil means it was saved.
func (s *Service) replyCatalogError(w http.ResponseWriter, err error) {
	if err == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	status, message := catalogProblem(err)
	if status == http.StatusInternalServerError {
		s.fail(w, err)
		return
	}
	sale.ReplyError(w, status, message)
}

func catalogProblem(err error) (int, string) {
	var list ListProblem
	switch {
	case errors.As(err, &list):
		return http.StatusBadRequest, string(list)
	case errors.Is(err, ErrInvalidProduct):
		return http.StatusBadRequest, fmt.Sprintf("Escribe un nombre de hasta %d letras, un precio de $0.01 a %s, un código de 8 a 14 números y existencias sin negativos.", maxNameLength, pesos(maxPriceCents))
	case errors.Is(err, ErrBarcodeTaken):
		return http.StatusConflict, "Ese código ya es de otro de tus productos."
	case errors.Is(err, ErrRepeatedName):
		return http.StatusBadRequest, "Ya está más arriba en la lista."
	case errors.Is(err, ErrInvalidStock):
		return http.StatusBadRequest, "Escribe una cantidad de 0 a 1,000,000 kg o 1,000,000,000 piezas."
	case errors.Is(err, ErrTooMany):
		return http.StatusBadRequest, fmt.Sprintf("Llegaste al máximo de %d productos. Quita alguno para agregar otro.", maxProductCount)
	case errors.Is(err, ErrEmptyList):
		return http.StatusBadRequest, "La lista está vacía."
	case errors.Is(err, ErrLongList):
		return http.StatusBadRequest, fmt.Sprintf("Sube hasta %d productos a la vez.", maxImport)
	case errors.Is(err, ErrNotFound):
		return http.StatusNotFound, notFoundText
	default:
		return http.StatusInternalServerError, ""
	}
}

func (s *Service) showDay(w http.ResponseWriter, r *http.Request, merchant sale.Merchant) {
	report, err := s.Day(r.Context(), merchant.InstallID, r.URL.Query().Get("date"))
	switch {
	case errors.Is(err, ErrInvalidDate):
		sale.ReplyError(w, http.StatusBadRequest, "Esa fecha no existe.")
	case err != nil:
		s.fail(w, err)
	default:
		sale.Reply(w, http.StatusOK, report)
	}
}

func (s *Service) showInsights(w http.ResponseWriter, r *http.Request, merchant sale.Merchant) {
	days, err := ParsePeriod(r.URL.Query().Get("days"))
	if err != nil {
		sale.ReplyError(w, http.StatusBadRequest, "Elige 7, 30 o 90 días.")
		return
	}
	report, err := s.Insights(r.Context(), merchant.InstallID, days)
	if err != nil {
		s.fail(w, err)
		return
	}
	sale.Reply(w, http.StatusOK, report)
}

// maxListBytes fits a list of maxImport products; the kit's ReadJSON takes 16 KiB.
const maxListBytes = 256 << 10

func (s *Service) importList(w http.ResponseWriter, r *http.Request, merchant sale.Merchant) {
	var in struct {
		CSV string `json:"csv"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxListBytes)).Decode(&in); err != nil {
		sale.ReplyError(w, http.StatusBadRequest, "El archivo es muy grande o no se pudo leer.")
		return
	}
	products, lines, err := ReadList(in.CSV)
	if err == nil {
		var imported Imported
		if imported, err = s.AddProducts(r.Context(), merchant.InstallID, products); err == nil {
			sale.Reply(w, http.StatusCreated, imported)
			return
		}
	}
	s.replyListError(w, err, func(i int) string { return fmt.Sprintf("Renglón %d", lines[i]) })
}

func (s *Service) addMany(w http.ResponseWriter, r *http.Request, merchant sale.Merchant) {
	var in struct {
		Products []Product `json:"products"`
	}
	if !sale.ReadJSON(w, r, &in) {
		return
	}
	imported, err := s.AddProducts(r.Context(), merchant.InstallID, in.Products)
	if err == nil {
		sale.Reply(w, http.StatusCreated, imported)
		return
	}
	s.replyListError(w, err, func(i int) string { return in.Products[i].Name })
}

// replyListError names the product that stopped a list, so the owner knows what to fix.
func (s *Service) replyListError(w http.ResponseWriter, err error, where func(int) string) {
	var failed *ImportError
	if !errors.As(err, &failed) {
		s.replyCatalogError(w, err)
		return
	}
	status, message := catalogProblem(failed.Err)
	if status == http.StatusInternalServerError {
		s.fail(w, err)
		return
	}
	sale.ReplyError(w, status, where(failed.Index)+": "+message)
}

const notFoundText = "Ese producto ya no existe. Recarga la pantalla."

func (s *Service) fail(w http.ResponseWriter, err error) {
	s.log.Error("caja", "error", err)
	sale.ReplyError(w, http.StatusInternalServerError, "Algo falló. Intenta otra vez.")
}

// pesos writes whole pesos the way the screens do: $50,000.
func pesos(cents int64) string {
	digits := strconv.FormatInt(cents/100, 10)
	for i := len(digits) - 3; i > 0; i -= 3 {
		digits = digits[:i] + "," + digits[i:]
	}
	return "$" + digits
}
