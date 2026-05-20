package repository

import (
	"database/sql"

	"github.com/gabrielribeirofsouza/gestao-de-pedidos-api/entity"
)

type OrderRepository interface {
	CreateOrder(tx *sql.Tx, order entity.Order) (string, error)
	BuscarPedido(tx *sql.Tx, orderId string) (entity.Order, error)
	AlterarStatus(tx *sql.Tx, orderId string, newStatus string) (string, error)
	CreateOrderItem(tx *sql.Tx, orderId string, orderItem entity.OrderItem) (string, error)
	BuscarItemsPedido(orderId string) ([]entity.OrderItem, error)
	BeginTx() (*sql.Tx, error)
}
type orderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) OrderRepository {
	return &orderRepository{
		db: db,
	}
}

func (or *orderRepository) CreateOrder(tx *sql.Tx, order entity.Order) (string, error) {
	var id string
	err := tx.QueryRow(
		`INSERT INTO "orders" (user_id, status, total, created_at)
		 VALUES($1, 'PENDING', $3, $4)
		 RETURNING id`, order.UserID, order.Total, order.CreatedAt).Scan(&id)
	if err != nil {
		return "", err
	}
	return id, nil
}
func (or *orderRepository) CreateOrderItem(tx *sql.Tx, orderId string, orderItem entity.OrderItem) (string, error) {
	var id string
	err := tx.QueryRow(`INSERT INTO "order_item" (order_id, name, product_id, quantity, price)
  						 VALUES($1, $2, $3, $4, $5) RETURNING id`, orderId, orderItem.Name, orderItem.ProductID, orderItem.Quantity, orderItem.Price).Scan(&id)
	if err != nil {
		return "", err
	}
	return id, nil
}

func (or *orderRepository) BuscarPedido(tx *sql.Tx, orderId string) (entity.Order, error) {
	var order entity.Order
	err := or.db.QueryRow(`SELECT id, user_id, status, total FROM "orders"
						   WHERE id=$1
						   FOR UPDATE`, orderId).Scan(
		&order.ID,
		&order.UserID,
		&order.Status,
		&order.Total)
	if err != nil {
		return order, err
	}
	items, err := or.BuscarItemsPedido(orderId)
	if err != nil {
		return order, err
	}
	order.Items = items
	return order, nil
}
func (or *orderRepository) BuscarItemsPedido(orderId string) ([]entity.OrderItem, error) {
	var items []entity.OrderItem
	rows, err := or.db.Query(`SELECT id, name, order_id, price, product_id, quantity FROM "order_item"
							  WHERE order_id=$1`, orderId)
	if err != nil {
		return items, err
	}
	defer rows.Close()

	for rows.Next() {
		var item entity.OrderItem
		err := rows.Scan(&item.ID,
			&item.Name,
			&item.OrderID,
			&item.Price,
			&item.ProductID,
			&item.Quantity,
		)
		if err != nil {
			return items, err
		}
		items = append(items, item)
	}
	err = rows.Err()
	if err != nil {
		return items, err
	}

	return items, nil
}
func (or *orderRepository) AlterarStatus(tx *sql.Tx, orderId string, newStatus string) (string, error) {
	var id string
	err := tx.QueryRow(`UPDATE "orders" set status=$1 where id=$2 RETURNING id`, newStatus, orderId).Scan(&id)
	if err != nil {
		return "", err
	}
	return id, nil
}

func (or *orderRepository) BeginTx() (*sql.Tx, error) {
	return or.db.Begin()
}
