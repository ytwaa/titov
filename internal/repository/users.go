package repository

import (
	"database/sql"
	"errors"
	"strings"

	"expense-tracker/internal/models"
)

var ErrEmailTaken = errors.New("почта уже зарегистрирована")

type UserRepository interface {
	CreateUser(user models.User) (models.User, error)
	GetUserByEmail(email string) (models.User, error)
}

func (r *SQLiteRepository) CreateUser(user models.User) (models.User, error) {
	result, err := r.db.Exec(
		`INSERT INTO users (email, password_hash) VALUES (?, ?)`,
		user.Email,
		user.PasswordHash,
	)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return models.User{}, ErrEmailTaken
		}
		return models.User{}, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return models.User{}, err
	}
	user.ID = id
	return user, nil
}

func (r *SQLiteRepository) GetUserByEmail(email string) (models.User, error) {
	var user models.User
	err := r.db.QueryRow(
		`SELECT id, email, password_hash FROM users WHERE email = ?`,
		email,
	).Scan(&user.ID, &user.Email, &user.PasswordHash)
	if errors.Is(err, sql.ErrNoRows) {
		return models.User{}, ErrNotFound
	}
	if err != nil {
		return models.User{}, err
	}
	return user, nil
}
