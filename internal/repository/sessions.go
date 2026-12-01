package repository

import (
	"database/sql"
	"errors"
	"time"

	"expense-tracker/internal/models"
)

type SessionRepository interface {
	CreateSession(session models.Session) error
	GetSession(id string) (models.Session, error)
	DeleteSession(id string) error
}

func (r *SQLiteRepository) CreateSession(session models.Session) error {
	_, err := r.db.Exec(
		`INSERT INTO sessions (session_id, user_id, expires_at) VALUES (?, ?, ?)`,
		session.ID,
		session.UserID,
		session.ExpiresAt.UTC().Format(time.RFC3339),
	)
	return err
}

func (r *SQLiteRepository) GetSession(id string) (models.Session, error) {
	var session models.Session
	var expires string
	err := r.db.QueryRow(
		`SELECT session_id, user_id, expires_at FROM sessions WHERE session_id = ?`,
		id,
	).Scan(&session.ID, &session.UserID, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return models.Session{}, ErrNotFound
	}
	if err != nil {
		return models.Session{}, err
	}
	parsed, err := time.Parse(time.RFC3339, expires)
	if err != nil {
		return models.Session{}, err
	}
	session.ExpiresAt = parsed
	return session, nil
}

func (r *SQLiteRepository) DeleteSession(id string) error {
	_, err := r.db.Exec(`DELETE FROM sessions WHERE session_id = ?`, id)
	return err
}
