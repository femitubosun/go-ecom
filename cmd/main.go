package main

import (
	"context"
	"log/slog"
	"os"

	repo "github.com/femitbuosun/go-ecom/internal/adapters/postgresql/sqlc"
	"github.com/femitbuosun/go-ecom/internal/env"
	"github.com/femitbuosun/go-ecom/internal/orders"
	"github.com/femitbuosun/go-ecom/internal/products"
	"github.com/jackc/pgx/v5"
)

func main() {
	ctx := context.Background()

	cfg := config{
		addr: ":3000",
		db: dbConfig{
			dsn: env.GetEnv("GOOSE_DBSTRING", "user=postgres password=postgres dbname=go-ecom host=localhost port=5432 sslmode=disable"),
		},
	}

	conn, err := pgx.Connect(ctx, cfg.db.dsn)
	if err != nil {
		slog.Error("Failed to connect to database", "err", err)
		panic(err)

	}
	defer conn.Close(ctx)
	slog.Info("Connected to database", "dsn", cfg.db.dsn)

	api := application{
		config: cfg,
		db:     conn,
		services: services{
			products: products.NewService(repo.New(conn)),
			orders:   orders.NewService(repo.New(conn)),
		},
	}
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	slog.SetDefault(logger)

	if err := api.run(api.mount()); err != nil {
		slog.Error("Server has failed to start", "err", err)
		os.Exit(1)
	}

}
