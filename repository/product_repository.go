package repository

import (
	"database/sql"
	"strconv"

	"github.com/gabrielribeirofsouza/gestao-de-pedidos-api/entity"
)

type ProductRepository interface {
	ConsultarEstoque(product string) (string, error)
	CadastrarProduto(product entity.Product) (string, error)
	BuscarProduto(id string) (entity.Product, error)
	UpdateStock(tx *sql.Tx, idProduct string, newStock int) error
	BuscarProdutoTx(tx *sql.Tx, id string) (entity.Product, error)
}

type productRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) ProductRepository {
	return &productRepository{
		db: db}
}

func (pr *productRepository) ConsultarEstoque(product string) (string, error) {
	var quantity int
	err := pr.db.QueryRow("SELECT quantity FROM product WHERE name = $1", product).Scan(&quantity)
	if err != nil {
		return "", err
	}
	dataFormat := strconv.Itoa(quantity)
	return dataFormat, nil
}
func (pr *productRepository) CadastrarProduto(product entity.Product) (string, error) {
	var id string
	err := pr.db.QueryRow(`
		INSERT INTO "product" (name, price, stock)
		VALUES($1, $2, $3) 

		ON CONFLICT (name)
		DO UPDATE SET 
			stock = product.stock + EXCLUDED.stock

	   	RETURNING id`,
		product.Name,
		product.Price,
		product.Stock,
	).Scan(&id)
	if err != nil {
		return "", err
	}
	return id, nil
}
func (pr *productRepository) BuscarProduto(id string) (entity.Product, error) {
	var product entity.Product
	err := pr.db.QueryRow(
		`SELECT id, name, price, stock
         FROM product
         WHERE id = $1`,
		id,
	).Scan(
		&product.ID,
		&product.Name,
		&product.Price,
		&product.Stock,
	)

	if err != nil {
		return entity.Product{}, err
	}

	return product, nil
}

func (pr *productRepository) UpdateStock(tx *sql.Tx, idProduct string, newStock int) error {
	var respStock int
	err := tx.QueryRow(`
	UPDATE "product"
	SET stock= $1
	WHERE id= $2
	RETURNING product_stock
	`, idProduct, newStock).Scan(&respStock)
	if err != nil {
		return err
	}
	return nil
}

func (pr *productRepository) BuscarProdutoTx(tx *sql.Tx, id string) (entity.Product, error) {
	var product entity.Product
	err := tx.QueryRow(
		`SELECT id, name, price, stock
         FROM product
         WHERE id = $1
		 FOR UPDATE`,
		id,
	).Scan(
		&product.ID,
		&product.Name,
		&product.Price,
		&product.Stock,
	)

	if err != nil {
		return entity.Product{}, err
	}

	return product, nil
}
