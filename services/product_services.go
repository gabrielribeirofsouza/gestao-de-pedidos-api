package services

import (
	"github.com/gabrielribeirofsouza/gestao-de-pedidos-api/entity"
	"github.com/gabrielribeirofsouza/gestao-de-pedidos-api/repository"
)

type ProductService interface {
	ConsultarEstoque(product string) (string, error)
	CriarProduto(product entity.Product) (string, error)
	BuscarProduto(id string) (entity.Product, error)
}

type productService struct {
	repo repository.ProductRepository
}

func NewProductService(r repository.ProductRepository) ProductService{
	return &productService{
		repo: r,
	}
}

func (ps *productService) ConsultarEstoque(product string) (string, error){
	response, err := ps.repo.ConsultarEstoque(product)
	if err != nil{
		return "", err
	}
	return response, nil
}

func(ps *productService) CriarProduto(product entity.Product) (string, error){
	response, err := ps.repo.CadastrarProduto(product)
	if err != nil{
		return "", err
	}
	return response,nil
}

func(ps *productService) BuscarProduto(id string) (entity.Product, error){
	response, err := ps.repo.BuscarProduto(id)
	if err !=nil{
		return entity.Product{}, err
	}
	return response, nil
}