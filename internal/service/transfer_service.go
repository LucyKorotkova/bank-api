package service

import (
	"errors"
	"strconv"

	"bank-api/internal/repository"

	"github.com/sirupsen/logrus"
)

type TransferService struct {
	transferRepo *repository.TransferRepository
	accountRepo  *repository.AccountRepository
	emailService *EmailService
}

func NewTransferService(
	tRepo *repository.TransferRepository,
	aRepo *repository.AccountRepository,
	email *EmailService,
) *TransferService {
	return &TransferService{
		transferRepo: tRepo,
		accountRepo:  aRepo,
		emailService: email,
	}
}

func (s *TransferService) Transfer(userID string, fromID, toID int, amount float64) error {

	if amount <= 0 {
		return errors.New("amount must be greater than zero")
	}

	uid, err := strconv.Atoi(userID)
	if err != nil {
		return errors.New("invalid user id")
	}

	isOwner, err := s.accountRepo.IsOwner(fromID, uid)
	if err != nil {
		return err
	}

	if !isOwner {
		return errors.New("forbidden: not your account")
	}

	err = s.transferRepo.Transfer(fromID, toID, amount)
	if err != nil {
		logrus.WithError(err).Error("Transfer failed")
		return err
	}

	logrus.Info("Transfer completed successfully")

	s.emailService.Send(
		" LucyKorotkovaS@yandex.ru",
		"Transfer completed",
		"<h1>Your transfer was successful</h1>",
	)

	return nil
}