package repository

import (
	"database/sql"
	"time"

	"bank-api/internal/models"
)

type CreditRepository struct {
	db *sql.DB
}

func NewCreditRepository(db *sql.DB) *CreditRepository {
	return &CreditRepository{db: db}
}

func (r *CreditRepository) Create(credit *models.Credit) error {

	query := `
	INSERT INTO credits (user_id, principal, interest_rate, months, monthly_payment)
	VALUES ($1, $2, $3, $4, $5)
	RETURNING id, created_at
	`

	return r.db.QueryRow(
		query,
		credit.UserID,
		credit.Principal,
		credit.InterestRate,
		credit.Months,
		credit.MonthlyPayment,
	).Scan(&credit.ID, &credit.CreatedAt)
}

func (r *CreditRepository) CreateSchedule(creditID int, dueDate time.Time, amount float64) error {

	query := `
	INSERT INTO payment_schedules (credit_id, due_date, amount)
	VALUES ($1, $2, $3)
	`

	_, err := r.db.Exec(query, creditID, dueDate, amount)

	return err
}

func (r *CreditRepository) GetDuePayments() ([]models.PaymentSchedule, error) {

	query := `
	SELECT id, credit_id, due_date, amount, paid
	FROM payment_schedules
	WHERE paid = false AND due_date <= CURRENT_DATE
	`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var schedules []models.PaymentSchedule

	for rows.Next() {
		var s models.PaymentSchedule
		err := rows.Scan(&s.ID, &s.CreditID, &s.DueDate, &s.Amount, &s.Paid)
		if err != nil {
			return nil, err
		}
		schedules = append(schedules, s)
	}

	return schedules, nil
}

func (r *CreditRepository) MarkAsPaid(id int) error {
	_, err := r.db.Exec(
		`UPDATE payment_schedules SET paid = true WHERE id = $1`,
		id,
	)
	return err
}