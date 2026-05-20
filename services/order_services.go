package services

import (
	"errors"

	dto "github.com/gabrielribeirofsouza/gestao-de-pedidos-api/DTO"
	"github.com/gabrielribeirofsouza/gestao-de-pedidos-api/entity"
	"github.com/gabrielribeirofsouza/gestao-de-pedidos-api/repository"
)

type OrderService interface {
	CreateOrder(order entity.Order) (string, error)
	Cancellation(orderId string) (*dto.OrderResponseCancell, error)
	Paid(orderId string, value float64) (*dto.OrderResponsePaid, error)
	Shipped(orderId string) (*dto.OrderResponseShipped, error)
	Delivered(orderId string) (*dto.OrderResponseDelivered, error)
}
type orderService struct {
	repo        repository.OrderRepository
	repoProduct repository.ProductRepository
}

func NewOrderService(repo repository.OrderRepository, repoProduct repository.ProductRepository) OrderService {
	return &orderService{
		repo:        repo,
		repoProduct: repoProduct,
	}
}
func (os *orderService) CreateOrder(order entity.Order) (string, error) {
	if len(order.Items) == 0 {
		return "", errors.New("Não possui items")
	}
	tx, err := os.repo.BeginTx()
	if err != nil {
		return "", err
	}

	defer tx.Rollback()

	for i, item := range order.Items {
		product, err := os.repoProduct.BuscarProdutoTx(tx, item.ProductID)
		if err != nil {
			return "", errors.New("Produto não encontrado")
		}
		if product.Stock < item.Quantity {
			return "", errors.New("Estoque esgotado")
		}
		order.Total += product.Price * float64(item.Quantity)
		order.Items[i].Price = product.Price
		newStock := product.Stock - item.Quantity

		err = os.repoProduct.UpdateStock(tx, item.ProductID, newStock)
		if err != nil {
			return "", errors.New("[ERROR]")
		}
	}
	response, err := os.repo.CreateOrder(tx, order)
	if err != nil {
		return "", err
	}
	for _, orderItem := range order.Items {
		_, err := os.repo.CreateOrderItem(tx, response, entity.OrderItem{Name: orderItem.Name,
			ProductID: orderItem.ProductID, Quantity: orderItem.Quantity, Price: orderItem.Price})
		if err != nil {
			return "", errors.New("[ERROR] - Erro ao vincular orderItem")
		}
	}
	err = tx.Commit()
	if err != nil {
		return "", err
	}
	return response, nil
}
func (os *orderService) Cancellation(orderId string) (*dto.OrderResponseCancell, error) {
	tx, err := os.repo.BeginTx()
	defer tx.Rollback()
	if err != nil {
		return &dto.OrderResponseCancell{}, err
	}
	response, err := os.repo.BuscarPedido(tx, orderId)
	if err != nil {
		return &dto.OrderResponseCancell{}, err
	}
	if response.Status != "PENDING" {
		return &dto.OrderResponseCancell{
			Message: "[ERROR] - O pedido não pode ser cancelado",
		}, err
	}
	for _, item := range response.Items {
		produto, err := os.repoProduct.BuscarProduto(item.ProductID)
		if err != nil {
			return &dto.OrderResponseCancell{
				Message: "[ERROR] - Pedido não encontrado",
			}, err
		}
		newStock := produto.Stock + item.Quantity
		err = os.repoProduct.UpdateStock(tx, produto.ID, newStock)
		if err != nil {
			return &dto.OrderResponseCancell{
				Message: "[ERROR]",
			}, err
		}
	}
	responseId, err := os.repo.AlterarStatus(tx, orderId, "CANCELED")
	if err != nil {
		return &dto.OrderResponseCancell{
			Message: "[ERROR]",
		}, err
	}
	err = tx.Commit()
	if err != nil {
		return &dto.OrderResponseCancell{}, err
	}
	return &dto.OrderResponseCancell{
		Message: "Pedido cancelado com sucesso",
		ID:      responseId,
	}, nil
}
func (os *orderService) Paid(orderId string, value float64) (*dto.OrderResponsePaid, error) {
	tx, err := os.repo.BeginTx()
	defer tx.Rollback()
	order, err := os.repo.BuscarPedido(tx, orderId)
	if err != nil {
		return &dto.OrderResponsePaid{}, err
	}
	if order.Status != "PENDING" {
		return &dto.OrderResponsePaid{}, errors.New("[ERROR] - O estado atual do pedido não pode ir para pagamento")
	}
	if order.Total > value {
		return &dto.OrderResponsePaid{}, errors.New("[ERROR] - Saldo insuficiente")
	}
	response, err := os.repo.AlterarStatus(tx, order.ID, "PAID")
	if err != nil {
		return &dto.OrderResponsePaid{}, err
	}
	err = tx.Commit()
	if err != nil {
		return &dto.OrderResponsePaid{}, err
	}
	return &dto.OrderResponsePaid{
		Message: "Pagamento realizado com sucesso",
		ID:      response,
	}, nil
}
func (os *orderService) Shipped(orderId string) (*dto.OrderResponseShipped, error) {
	tx, err := os.repo.BeginTx()
	defer tx.Rollback()
	if err != nil {
		return &dto.OrderResponseShipped{}, err
	}
	order, err := os.repo.BuscarPedido(tx, orderId)
	if err != nil {
		return &dto.OrderResponseShipped{}, err
	}
	if order.Status != "PAID" {
		return &dto.OrderResponseShipped{
			Message: "[ERROR] - O pedido não pode sair para entrega",
			ID:      order.ID,
		}, err
	}
	response, err := os.repo.AlterarStatus(tx, order.ID, "SHIPPED")
	if err != nil {
		return &dto.OrderResponseShipped{}, err
	}
	err = tx.Commit()
	if err != nil {
		return &dto.OrderResponseShipped{}, err
	}
	return &dto.OrderResponseShipped{
		Message: "Pedido enviado com sucesso",
		ID:      response,
	}, nil
}
func (os *orderService) Delivered(orderId string) (*dto.OrderResponseDelivered, error) {
	tx, err := os.repo.BeginTx()
	defer tx.Rollback()
	if err != nil {
		return &dto.OrderResponseDelivered{}, err
	}
	order, err := os.repo.BuscarPedido(tx, orderId)
	if err != nil {
		return &dto.OrderResponseDelivered{}, err
	}
	if order.Status != "SHIPPED" {
		return &dto.OrderResponseDelivered{
			Message: "[ERROR] - O pedido não pode sair para entrega",
			ID:      order.ID,
		}, err
	}
	response, err := os.repo.AlterarStatus(tx, order.ID, "DELIVERED")
	if err != nil {
		return &dto.OrderResponseDelivered{}, err
	}
	err = tx.Commit()
	if err != nil {
		return &dto.OrderResponseDelivered{}, err
	}
	return &dto.OrderResponseDelivered{
		Message: "Pedido entregue com sucesso",
		ID:      response,
	}, nil
}
