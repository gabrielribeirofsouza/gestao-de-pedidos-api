package repository

import (
	"database/sql"

	"github.com/gabrielribeirofsouza/gestao-de-pedidos-api/entity"
)

type UserRepository interface {
	CadastrarUsuario(usario entity.User) (string, error)
}

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{
		db: db,
	}
}

func (us *userRepository) CadastrarUsuario(usuario entity.User) (string, error) {
	var id string

	err := us.db.QueryRow(
		`INSERT INTO "user" (name, typeuser, email, password)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id`,
		usuario.Name,
		usuario.TypeUser, usuario.Email, usuario.Password,
	).Scan(&id)

	if err != nil {
		return "", err
	}
	us.db.Close()
	return id, nil
}
