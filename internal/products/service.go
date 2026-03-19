package products

import (
	"context"

	repo "github.com/femitbuosun/go-ecom/internal/adapters/postgresql/sqlc"
)

func NewService(repo repo.Querier) Service {
	return &svc{repo: repo}
}

func (s *svc) ListProducts(ctx context.Context) ([]repo.Product, error) {
	return s.repo.ListProducts(ctx)
}

func (s *svc) GetProductById(ctx context.Context, id int64) (repo.Product, error) {
	return s.repo.GetProductById(ctx, id)
}

func (s *svc) CreateProduct(ctx context.Context, i CreateProductInput) (repo.Product, error) {
	return s.repo.CreateProduct(ctx, repo.CreateProductParams{
		Name:         i.Name,
		PriceInCents: int32(i.PriceInCents),
		Quantity:     int32(i.Quantity),
	})
}

type Service interface {
	ListProducts(ctx context.Context) ([]repo.Product, error)
	GetProductById(ctx context.Context, id int64) (repo.Product, error)
	CreateProduct(ctx context.Context, i CreateProductInput) (repo.Product, error)
}

type svc struct {
	repo repo.Querier
}

type CreateProductInput struct {
	Name         string
	PriceInCents int64
	Quantity     int64
}
