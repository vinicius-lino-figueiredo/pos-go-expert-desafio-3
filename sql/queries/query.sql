-- name: ListOrders :many
SELECT * FROM orders;

-- name: CreateOrder :one
INSERT INTO orders (id, price, tax, final_price)
VALUES (?, ?, ?, ?)
RETURNING *;
