package services

import (
	dto "github.com/gabrielribeirofsouza/gestao-de-pedidos-api/DTO"
	"github.com/gabrielribeirofsouza/gestao-de-pedidos-api/config"
	"github.com/gabrielribeirofsouza/gestao-de-pedidos-api/entity"
	"github.com/gabrielribeirofsouza/gestao-de-pedidos-api/repository"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	GetUser(email string, password string) (*dto.LoginResponse, error)
	CreateUser(user entity.User) (*dto.ResponseRegister, error)
}
type authService struct {
	repo     repository.AuthRepository
	repoUser repository.UserRepository
}

func NewAuthService(repo repository.AuthRepository, repoUser repository.UserRepository) AuthService {
	return &authService{
		repo:     repo,
		repoUser: repoUser,
	}
}
func (as *authService) GetUser(email string, password string) (*dto.LoginResponse, error) {
	response, err := as.repo.GetUser(email)
	if err != nil {
		return nil, err
	}
	err = bcrypt.CompareHashAndPassword([]byte(response.Password), []byte(password))
	if err != nil {
		return nil, err
	}
	token, err := config.GenerateToken(response.ID)
	if err != nil {
		return nil, err
	}
	return &dto.LoginResponse{Token: token}, nil
}
func (as *authService) CreateUser(user entity.User) (*dto.ResponseRegister, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user.Password = string(hash)
	response, err := as.repoUser.CadastrarUsuario(user)
	if err != nil {
		return &dto.ResponseRegister{
			Message: "[ERROR]",
			ID:      "",
		}, err
	}
	return &dto.ResponseRegister{
		Message: "Usuário criado com sucesso",
		ID:      response,
	}, nil
}
