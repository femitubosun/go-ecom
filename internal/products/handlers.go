package products

import (
	"log"
	"net/http"

	"github.com/femitbuosun/go-ecom/internal/json"
	"github.com/femitbuosun/go-ecom/internal/url"
)

/**
 * This is a constructor function for the handler struct.
 */
func NewHandler(service Service) *handler {
	return &handler{service: service}
}

func (h *handler) ListProducts(w http.ResponseWriter, r *http.Request) {
	//1. Call service to list the products

	products, err := h.service.ListProducts(r.Context())
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		json.Write(w, http.StatusInternalServerError, nil)
		return
	}

	//2. Return JSON in an HTTP response
	json.Write(w, http.StatusOK, products)
}

func (h *handler) GetProductById(w http.ResponseWriter, r *http.Request) {
	idString := r.PathValue("id")
	id, err := url.ParseID(idString)

	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		json.Write(w, http.StatusBadRequest, nil)
		return
	}
	product, err := h.service.GetProductById(r.Context(), id)
	if err != nil {
		log.Println(err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		json.Write(w, http.StatusInternalServerError, nil)
		return
	}

	json.Write(w, http.StatusOK, product)
}

func (h *handler) CreateProduct(w http.ResponseWriter, r *http.Request) {

}

type handler struct {
	service Service
}

type CreateProductRequest struct {
	Name         string `json:"name"`
	PriceInCents int64  `json:"priceInCents"`
	Quantity     int64  `json:"quantity"`
}
