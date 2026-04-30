package service

import (
	"strconv"

	"bank-api/internal/models"
	"bank-api/internal/repository"
)

type AccountService struct {
	repo *repository.AccountRepository
}

func NewAccountService(r *repository.AccountRepository) *AccountService {
	return &AccountService{repo: r}
}

func (s *AccountService) Create(userID string) (*models.Account, error) {
	id, _ := strconv.Atoi(userID)

	account := &models.Account{
		UserID:   id,
		Balance:  0,
		Currency: "RUB",
	}

	err := s.repo.Create(account)
	if err != nil {
		return nil, err
	}

	return account, nil
}

func (s *AccountService) GetUserAccounts(userID string) ([]models.Account, error) {
	id, _ := strconv.Atoi(userID)
	return s.repo.GetByUserID(id)
}