package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"time"

	"bank-api/internal/models"
	"bank-api/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

type CardService struct {
	repo        *repository.CardRepository
	accountRepo *repository.AccountRepository
}

func NewCardService(r *repository.CardRepository, a *repository.AccountRepository) *CardService {
	return &CardService{
		repo:        r,
		accountRepo: a,
	}
}

func (s *CardService) CreateCard(userID string, accountID int) (*models.Card, error) {

	uid, err := strconv.Atoi(userID)
	if err != nil {
		return nil, errors.New("invalid user id")
	}

	isOwner, err := s.accountRepo.IsOwner(accountID, uid)
	if err != nil {
		return nil, err
	}
	if !isOwner {
		return nil, errors.New("forbidden: not your account")
	}

	cardNumber := generateCardNumber()

	expiry := time.Now().AddDate(3, 0, 0).Format("01/06")


	cvv := fmt.Sprintf("%03d", rand.Intn(1000))
	cvvHash, err := bcrypt.GenerateFromPassword([]byte(cvv), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}


	hmacValue := computeHMAC(cardNumber)

	card := &models.Card{
		AccountID:  accountID,
		CardNumber: cardNumber,
		ExpiryDate: expiry,
	}


	err = s.repo.Create(card, string(cvvHash), hmacValue)
	if err != nil {
		return nil, err
	}

	return card, nil
}

func computeHMAC(data string) string {
	secret := os.Getenv("HMAC_SECRET")
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}