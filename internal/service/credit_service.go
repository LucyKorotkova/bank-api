package service

import (
	"math"
	"time"

	"bank-api/internal/models"
	"bank-api/internal/repository"
)

type CreditService struct {
	repo *repository.CreditRepository
}

func NewCreditService(r *repository.CreditRepository) *CreditService {
	return &CreditService{repo: r}
}

func CalculateAnnuity(principal float64, annualRate float64, months int) float64 {

	monthlyRate := annualRate / 100 / 12

	pow := math.Pow(1+monthlyRate, float64(months))

	payment := principal * (monthlyRate * pow) / (pow - 1)

	return math.Round(payment*100) / 100
}


func (s *CreditService) CreateCredit(userID int, principal float64, rate float64, months int) (*models.Credit, error) {

	monthlyPayment := CalculateAnnuity(principal, rate, months)

	credit := &models.Credit{
		UserID:         userID,
		Principal:      principal,
		InterestRate:   rate,
		Months:         months,
		MonthlyPayment: monthlyPayment,
	}


	err := s.repo.Create(credit)
	if err != nil {
		return nil, err
	}

	for i := 1; i <= months; i++ {

		dueDate := time.Now().AddDate(0, i, 0)

		err := s.repo.CreateSchedule(
			credit.ID,
			dueDate,
			monthlyPayment,
		)
		if err != nil {
			return nil, err
		}
	}

	return credit, nil
}