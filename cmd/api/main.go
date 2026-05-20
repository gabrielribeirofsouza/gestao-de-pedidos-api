package main

import (
	"log"
	"net/http"

	"github.com/gabrielribeirofsouza/gestao-de-pedidos-api/config"
	"github.com/gabrielribeirofsouza/gestao-de-pedidos-api/controller"
	"github.com/gabrielribeirofsouza/gestao-de-pedidos-api/repository"
	"github.com/gabrielribeirofsouza/gestao-de-pedidos-api/services"
)

func main() {
	db, err := config.SetupDB()
	if err != nil {
		log.Println(err)
	}
	defer db.Close()

	productRepo := repository.NewProductRepository(db)
	userRepo := repository.NewUserRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	authRepo := repository.NewAuthRepository(db)

	productService := services.NewProductService(productRepo)
	userService := services.NewUserService(userRepo)
	orderService := services.NewOrderService(orderRepo, productRepo)
	authService := services.NewAuthService(authRepo, userRepo)

	productController := controller.NewProductController(productService)
	orderController := controller.NewOrderController(orderService)
	authController := controller.NewAuthController(authService, userService)

	http.HandleFunc("/consultarEstoque", productController.ConsultarEstoque)
	http.HandleFunc("/cadastrarProduto", productController.CriarProduto)

	http.HandleFunc("/createOrder", orderController.CreateOrder)
	http.HandleFunc("/cancellOrder", orderController.CancellationOrder)

	http.HandleFunc("/auth/login", authController.Login)
	http.HandleFunc("/auth/register", authController.Register)
}
