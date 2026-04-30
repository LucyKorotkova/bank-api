package repository

import (
	"database/sql"
	"bank-api/internal/models"
)

type AccountRepository struct {
	db *sql.DB
}

func NewAccountRepository(db *sql.DB) *AccountRepository {
	return &AccountRepository{db: db}
}

func (r *AccountRepository) Create(account *models.Account) error {
	query := `
	INSERT INTO accounts (user_id, balance, currency)
	VALUES ($1, $2, $3)
	RETURNING id, created_at
	`

	return r.db.QueryRow(query,
		account.UserID,
		account.Balance,
		account.Currency,
	).Scan(&account.ID, &account.CreatedAt)
}

func (r *AccountRepository) GetByUserID(userID int) ([]models.Account, error) {
	query := `
	SELECT id, user_id, balance, currency, created_at
	FROM accounts
	WHERE user_id = $1
	`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var accounts []models.Account

	for rows.Next() {
		var acc models.Account
		err := rows.Scan(
			&acc.ID,
			&acc.UserID,
			&acc.Balance,
			&acc.Currency,
			&acc.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, acc)
	}

	return accounts, nil
}

func (r *AccountRepository) IsOwner(accountID int, userID int) (bool, error) {
	var exists bool

	query := `
	SELECT EXISTS(
		SELECT 1 FROM accounts WHERE id=$1 AND user_id=$2
	)
	`

	err := r.db.QueryRow(query, accountID, userID).Scan(&exists)
	return exists, err
}