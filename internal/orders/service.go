package orders

import (
	"context"
	"errors"
	"fmt"
	"time"

	repo "github.com/femitbuosun/go-ecom/internal/adapters/postgresql/sqlc"
)

func NewService(order repo.Querier) Service {
	return &svc{repo: order}
}

type Service interface {
	PlaceOrder(ctx context.Context, input CreateOrderInput) (Order, error)
}

type svc struct {
	repo repo.Querier
}

func (s *svc) PlaceOrder(ctx context.Context, input CreateOrderInput) (Order, error) {
	if len(input.Items) == 0 {
		return Order{}, errors.New("order must have at least one item")
	}

	order, err := s.repo.CreateOrder(ctx, input.CustomerId)
	if err != nil {
		return Order{}, fmt.Errorf("create order: %w", err)
	}

	orderItems := make([]repo.CreateOrderItemsParams, 0, len(input.Items))
	for _, item := range input.Items {
		product, err := s.repo.GetProductPriceById(ctx, item.ProductId)
		if err != nil {
			return Order{}, fmt.Errorf("get product price: %w", err)
		}

		orderItems = append(orderItems, repo.CreateOrderItemsParams{
			OrderID:      order.ID,
			ProductID:    item.ProductId,
			Quantity:     int32(item.Quantity),
			PriceInCents: int32(item.Quantity) * product.PriceInCents,
		})
	}

	count, err := s.repo.CreateOrderItems(ctx, orderItems)
	if err != nil {
		return Order{}, fmt.Errorf("create order items: %w", err)
	}
	if count != int64(len(orderItems)) {
		return Order{}, fmt.Errorf("expected %d order items, got %d", len(orderItems), count)
	}

	dbItems, err := s.repo.GetOrderItemsByOrderId(ctx, order.ID)
	if err != nil {
		return Order{}, fmt.Errorf("get order items: %w", err)
	}

	items := make([]Item, len(dbItems))
	for i, di := range dbItems {
		items[i] = Item{
			Id:        di.ID,
			ProductID: di.ProductID,
			Quantity:  di.Quantity,
		}
	}

	return Order{
		ID:         order.ID,
		CustomerId: order.CustomerID,
		CreatedAt:  order.CreatedAt.Time,
		Items:      items,
	}, nil
}

type CreateOrderInput struct {
	CustomerId int64
	Items      []CreateOrderItemInput
}

type CreateOrderItemInput struct {
	ProductId int64
	Quantity  int64
}

type Order struct {
	ID         int64     `json:"id"`
	CustomerId int64     `json:"customer_id"`
	CreatedAt  time.Time `json:"created_at"`
	Items      []Item    `json:"items"`
}

type Item struct {
	Id        int64 `json:"id"`
	ProductID int64 `json:"product_id"`
	Quantity  int32 `json:"quantity"`
}
