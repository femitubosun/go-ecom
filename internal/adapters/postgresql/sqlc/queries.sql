-- name: ListProducts :many
SELECT * FROM products;

-- name: GetProductById :one
SELECT * FROM products WHERE id = $1;

-- name: GetProductPriceById :one
SELECT id, price_in_cents FROM products WHERE id = $1;

-- name: CreateProduct :one
INSERT INTO products (name, price_in_cents, quantity) VALUES ($1, $2, $3) RETURNING *;


-- name: CreateOrder :one
INSERT INTO orders (customer_id) VALUES ($1) RETURNING *;

-- name: CreateOrderItems :copyfrom
INSERT INTO order_items (order_id, product_id, quantity, price_in_cents) VALUES ($1, $2, $3, $4);

-- name: GetOrderItemsByOrderId :many
SELECT * FROM order_items WHERE order_id = $1;
