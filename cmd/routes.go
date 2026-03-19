package main

import (
	"github.com/femitbuosun/go-ecom/internal/orders"
	"github.com/femitbuosun/go-ecom/internal/products"
	"github.com/go-chi/chi/v5"
)

func (app *application) registerProductRoutes(r chi.Router) {
	h := products.NewHandler(app.services.products)
	r.Get("/products", h.ListProducts)
	r.Get("/products/{id}", h.GetProductById)
}

func (app *application) registerOrderRoutes(r chi.Router) {
	h := orders.NewHandler(app.services.orders)
	r.Post("/orders", h.PlaceOrder)

}
