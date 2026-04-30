package models

import "time"

type Credit struct {
	ID             int       `json:"id"`
	UserID         int       `json:"user_id"`
	Principal      float64   `json:"principal"`
	InterestRate   float64   `json:"interest_rate"`
	Months         int       `json:"months"`
	MonthlyPayment float64   `json:"monthly_payment"`
	CreatedAt      time.Time `json:"created_at"`

}
type PaymentSchedule struct {
	ID       int
	CreditID int
	DueDate  time.Time
	Amount   float64
	Paid     bool
}