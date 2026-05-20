package controller

import (
	"encoding/json"
	"net/http"

	dto "github.com/gabrielribeirofsouza/gestao-de-pedidos-api/DTO"
	"github.com/gabrielribeirofsouza/gestao-de-pedidos-api/entity"
	"github.com/gabrielribeirofsouza/gestao-de-pedidos-api/services"
)

type ProductController struct {
	services services.ProductService
}

func NewProductController(s services.ProductService) *ProductController {
	return &ProductController{
		services: s,
	}
}

func (pc *ProductController) ConsultarEstoque(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	var req dto.ConsultarEstoqueRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	response, err := pc.services.ConsultarEstoque(req.Product)
	if err != nil {
		http.Error(w, "ERROR", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
func(pc *ProductController)CriarProduto(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodPost {
		http.Error(w, "Método não permitido", http.StatusMethodNotAllowed)
		return
	}

	var req entity.Product
	 err := json.NewDecoder(r.Body).Decode(&req); 
	 if err != nil{
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	response, err := pc.services.CriarProduto(req)
	if err != nil{
		http.Error(w, "[ERROR]", http.StatusInternalServerError)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
