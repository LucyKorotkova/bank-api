package repository

import (
	"database/sql"
	"errors"

	"bank-api/internal/models"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db}
}

func (r *UserRepository) Create(user *models.User) error {
	query := `
	INSERT INTO users (email, username, password)
	VALUES ($1, $2, $3)
	RETURNING id, created_at`

	return r.db.QueryRow(query,
		user.Email,
		user.Username,
		user.Password,
	).Scan(&user.ID, &user.CreatedAt)
}

func (r *UserRepository) GetByEmail(email string) (*models.User, error) {
	query := `
	SELECT id, email, username, password, created_at
	FROM users
	WHERE email=$1`

	row := r.db.QueryRow(query, email)

	user := &models.User{}
	err := row.Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.Password,
		&user.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, errors.New("user not found")
	}

	return user, err
}