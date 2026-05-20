package services

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/gabrielribeirofsouza/gestao-de-pedidos-api/entity"
)

// Mock compatível com a interface ProductRepository em repository/product_repository.go
type mockProductRepo struct{}

func (m *mockProductRepo) ConsultarEstoque(product string) (string, error)   { return "10", nil }
func (m *mockProductRepo) CadastrarProduto(p entity.Product) (string, error) { return "1", nil }
func (m *mockProductRepo) BuscarProduto(id string) (entity.Product, error) {
	if id == "1" {
		return entity.Product{ID: "1", Name: "Teste", Stock: 10, Price: 50.0}, nil
	}
	return entity.Product{}, errors.New("não encontrado")
}
func (m *mockProductRepo) BuscarProdutoTx(tx *sql.Tx, id string) (entity.Product, error) {
	return m.BuscarProduto(id)
}
func (m *mockProductRepo) UpdateStock(tx *sql.Tx, idProduct string, newStock int) error { return nil }

func TestProductService_ConsultarEstoque(t *testing.T) {
	repo := &mockProductRepo{}
	service := NewProductService(repo)

	resp, err := service.ConsultarEstoque("Teste")
	if err != nil {
		t.Errorf("Erro inesperado: %v", err)
	}

	if resp != "10" {
		t.Errorf("Esperado 10, recebeu %s", resp)
	}
}
