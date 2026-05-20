package services

import (
	"github.com/gabrielribeirofsouza/gestao-de-pedidos-api/entity"
	"github.com/gabrielribeirofsouza/gestao-de-pedidos-api/repository"
	"golang.org/x/crypto/bcrypt"
)

type UserServices interface {
	CriarUsuario(usario entity.User) (string, error)
}
type userService struct {
	repo repository.UserRepository
}

func NewUserService(ur repository.UserRepository) UserServices {
	return &userService{
		repo: ur}
}

func (us *userService) CriarUsuario(usuario entity.User) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(usuario.Password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	usuario.Password = string(hash)
	response, err := us.repo.CadastrarUsuario(usuario)
	if err != nil {
		return "", err
	}

	return response, nil
}
