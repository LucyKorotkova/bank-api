package repository

import (
	"database/sql"
	"errors"
)

type TransferRepository struct {
	db *sql.DB
}

func NewTransferRepository(db *sql.DB) *TransferRepository {
	return &TransferRepository{db: db}
}

func (r *TransferRepository) Transfer(fromID, toID int, amount float64) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	var balance float64
	err = tx.QueryRow(
		"SELECT balance FROM accounts WHERE id=$1 FOR UPDATE",
		fromID,
	).Scan(&balance)

	if err != nil {
		tx.Rollback()
		return err
	}

	if balance < amount {
		tx.Rollback()
		return errors.New("insufficient funds")
	}

	_, err = tx.Exec(
		"UPDATE accounts SET balance=balance-$1 WHERE id=$2",
		amount, fromID,
	)
	if err != nil {
		tx.Rollback()
		return err
	}

	_, err = tx.Exec(
		"UPDATE accounts SET balance=balance+$1 WHERE id=$2",
		amount, toID,
	)
	if err != nil {
		tx.Rollback()
		return err
	}

	_, err = tx.Exec(
		"INSERT INTO transactions (from_account_id, to_account_id, amount) VALUES ($1,$2,$3)",
		fromID, toID, amount,
	)
	if err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}