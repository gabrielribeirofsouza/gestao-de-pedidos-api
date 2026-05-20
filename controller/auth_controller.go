package controller

import (
	"encoding/json"
	"net/http"

	dto "github.com/gabrielribeirofsouza/gestao-de-pedidos-api/DTO"
	"github.com/gabrielribeirofsouza/gestao-de-pedidos-api/entity"
	"github.com/gabrielribeirofsouza/gestao-de-pedidos-api/services"
)

type AuthController struct {
	services     services.AuthService
	userServices services.UserServices
}

func NewAuthController(s services.AuthService, us services.UserServices) *AuthController {
	return &AuthController{
		services:     s,
		userServices: us,
	}
}

func (ac *AuthController) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "[ERROR] - Metodo inválido", http.StatusMethodNotAllowed)
		return
	}
	if r.Body == nil {
		http.Error(w, "[ERROR] - Body inválido", http.StatusBadRequest)
		return
	}
	var body dto.LoginRequest
	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		http.Error(w, "[ERROR]", http.StatusInternalServerError)
	}
	response, err := ac.services.GetUser(body.Email, body.Password)
	if err != nil {
		http.Error(w, "[ERROR] - Erro ao efetuar login", http.StatusUnauthorized)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
func (ac *AuthController) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "[ERROR] - Metodo inválido", http.StatusMethodNotAllowed)
		return
	}
	if r.Body == nil {
		http.Error(w, "[ERROR] - Body inválido", http.StatusBadRequest)
		return
	}
	var user entity.User
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, "[ERROR] - Erro ao decodificar o body", http.StatusInternalServerError)
		return
	}
	if user.Name == "" || user.Email == "" || user.Password == "" {
		http.Error(w, "[ERROR] - Dados inválidos", http.StatusBadGateway)
	}
	response, err := ac.services.CreateUser(user)
	if err != nil {
		http.Error(w, "[ERROR] - Erro ao criar usuário", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(response)
	if err != nil {
		http.Error(w, "[ERROR] - Erro ao encodificar resposta", http.StatusInternalServerError)
		return
	}
}
