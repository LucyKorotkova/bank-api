package repository

import (
	"database/sql"

	"bank-api/internal/models"
)

type CardRepository struct {
	db *sql.DB
}

func NewCardRepository(db *sql.DB) *CardRepository {
	return &CardRepository{db: db}
}

func (r *CardRepository) Create(card *models.Card, cvvHash string, hmacValue string) error {

	query := `
	INSERT INTO cards (account_id, card_number, expiry_date, cvv_hash, hmac)
	VALUES ($1, $2, $3, $4, $5)
	RETURNING id, created_at
	`

	return r.db.QueryRow(
		query,
		card.AccountID,
		card.CardNumber,
		card.ExpiryDate,
		cvvHash,
		hmacValue,
	).Scan(&card.ID, &card.CreatedAt)
}

func (r *CardRepository) GetByAccount(accountID int) ([]models.Card, error) {

	query := `
	SELECT id, account_id, card_number, expiry_date, created_at
	FROM cards
	WHERE account_id=$1
	`

	rows, err := r.db.Query(query, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cards []models.Card

	for rows.Next() {
		var card models.Card
		err := rows.Scan(
			&card.ID,
			&card.AccountID,
			&card.CardNumber,
			&card.ExpiryDate,
			&card.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		cards = append(cards, card)
	}

	return cards, nil
}