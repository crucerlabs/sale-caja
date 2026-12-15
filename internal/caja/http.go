package caja

import (
	"embed"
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
	mux.HandleFunc("PUT /settings/products/{id}", s.sale.AsMerchant(s.log, s.updateProduct))
	mux.HandleFunc("DELETE /settings/products/{id}", s.sale.AsMerchant(s.log, s.removeProduct))
	mux.HandleFunc("POST /settings/products/{id}/stock", s.sale.AsMerchant(s.log, s.receiveStock))
	mux.HandleFunc("PUT /settings/products/{id}/stock", s.sale.AsMerchant(s.log, s.countStock))
	mux.HandleFunc("GET /{file}", func(w http.ResponseWriter, r *http.Request) {
		switch name := r.PathValue("file"); name {
		case "caja.css", "register.js", "settings.js", "search.svg":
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
	switch {
	case err == nil:
		w.WriteHeader(http.StatusNoContent)
	case errors.Is(err, ErrInvalidProduct):
		sale.ReplyError(w, http.StatusBadRequest, fmt.Sprintf("Escribe un nombre de hasta %d letras, un precio de $0.01 a %s, un código de 8 a 14 números y existencias sin negativos.", maxNameLength, pesos(maxPriceCents)))
	case errors.Is(err, ErrBarcodeTaken):
		sale.ReplyError(w, http.StatusConflict, "Ese código ya es de otro de tus productos.")
	case errors.Is(err, ErrInvalidStock):
		sale.ReplyError(w, http.StatusBadRequest, "Escribe una cantidad de 0 a 1,000,000 kg o 1,000,000,000 piezas.")
	case errors.Is(err, ErrTooMany):
		sale.ReplyError(w, http.StatusBadRequest, fmt.Sprintf("Llegaste al máximo de %d productos. Quita alguno para agregar otro.", maxProductCount))
	case errors.Is(err, ErrNotFound):
		sale.ReplyError(w, http.StatusNotFound, notFoundText)
	default:
		s.fail(w, err)
	}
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
