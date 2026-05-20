package controller

import (
	"encoding/json"
	"net/http"

	"github.com/gabrielribeirofsouza/gestao-de-pedidos-api/entity"
	"github.com/gabrielribeirofsouza/gestao-de-pedidos-api/services"
)

type OrderController struct {
	services services.OrderService
}

func NewOrderController(s services.OrderService) *OrderController {
	return &OrderController{
		services: s,
	}
}
func (oc *OrderController) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var order entity.Order
	if r.Method != http.MethodPost {
		http.Error(w, "[ERROR] - Metódo não permitido", http.StatusNotAcceptable)
		return
	}
	err := json.NewDecoder(r.Body).Decode(&order)
	if err != nil {
		http.Error(w, "[ERROR] - Body inválido", http.StatusNotAcceptable)
		return
	}
	response, err := oc.services.CreateOrder(order)
	if err != nil {
		http.Error(w, "[ERROR]", http.StatusInternalServerError)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (oc *OrderController) CancellationOrder(w http.ResponseWriter, r *http.Request) {
	var order string
	if r.Method != http.MethodPost {
		http.Error(w, "[ERROR] - Metódo não permitido", http.StatusNotAcceptable)
		return
	}
	err := json.NewDecoder(r.Body).Decode(&order)
	if err != nil {
		http.Error(w, "[ERROR] - Body inválido", http.StatusNotAcceptable)
	}
	response, err := oc.services.Cancellation(order)
	if err != nil {
		http.Error(w, response.Message, http.StatusInternalServerError)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
