package repository

import (
	"database/sql"

	"github.com/gabrielribeirofsouza/gestao-de-pedidos-api/entity"
)

type AuthRepository interface {
	GetUser(email string) (entity.User, error)
}
type authRepository struct {
	db *sql.DB
}

func NewAuthRepository(db *sql.DB) AuthRepository {
	return &authRepository{
		db: db,
	}
}

func (ar *authRepository) GetUser(email string) (entity.User, error) {
	var user entity.User
	err := ar.db.QueryRow(`
	SELECT id, name, type_user FROM "user"
	WHERE email=$1
	`, email).Scan(&user.ID, &user.Name, &user.TypeUser, &user.Email, &user.Password)
	if err != nil {
		return user, err
	}
	return user, nil
}
