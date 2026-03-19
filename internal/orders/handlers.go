package orders

import (
	"encoding/json"
	"net/http"

	internaljson "github.com/femitbuosun/go-ecom/internal/json"
	"github.com/go-playground/validator/v10"
)

type Handler struct {
	service Service
}

var validate = validator.New()

func NewHandler(s Service) *Handler {
	return &Handler{
		service: s,
	}
}

func (h *Handler) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	var req PlaceOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		internaljson.Write(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	defer r.Body.Close()

	if err := validate.Struct(req); err != nil {
		internaljson.Write(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	items := make([]CreateOrderItemInput, len(req.Items))
	for i, item := range req.Items {
		items[i] = CreateOrderItemInput{
			ProductId: item.ProductID,
			Quantity:  item.Quantity,
		}
	}
	input := CreateOrderInput{
		CustomerId: req.CustomerID,
		Items:      items,
	}

	order, err := h.service.PlaceOrder(r.Context(), input)
	if err != nil {
		internaljson.Write(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	internaljson.Write(w, http.StatusCreated, order)
}

type PlaceOrderRequest struct {
	CustomerID int64              `json:"customerId" validate:"required,gt=0"`
	Items      []OrderItemRequest `json:"items" validate:"required,min=1,dive"`
}

type OrderItemRequest struct {
	ProductID int64 `json:"productId" validate:"required,gt=0"`
	Quantity  int64 `json:"quantity" validate:"required,gt=0"`
}
