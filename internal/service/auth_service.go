package service

import (
	"errors"
	"os"
	"strconv"
	"time"

	"bank-api/internal/models"
	"bank-api/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo *repository.UserRepository
}

func NewAuthService(repo *repository.UserRepository) *AuthService {
	return &AuthService{userRepo: repo}
}

func (s *AuthService) Register(email, username, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		logrus.WithError(err).Error("Failed to hash password")
		return err
	}

	user := &models.User{
		Email:    email,
		Username: username,
		Password: string(hash),
	}

	err = s.userRepo.Create(user)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"email": email,
		}).WithError(err).Error("User registration failed")
		return err
	}

	logrus.WithFields(logrus.Fields{
		"email": email,
	}).Info("User registered successfully")

	return nil
}

func (s *AuthService) Login(email, password string) (string, error) {
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"email": email,
		}).Warn("Login failed: user not found")
		return "", errors.New("invalid credentials")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"user_id": user.ID,
		}).Warn("Login failed: invalid password")
		return "", errors.New("invalid credentials")
	}

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		logrus.Error("JWT_SECRET is not configured")
		return "", errors.New("jwt secret not configured")
	}

	claims := jwt.RegisteredClaims{
		Subject:   strconv.Itoa(user.ID),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(secret))
	if err != nil {
		logrus.WithError(err).Error("Failed to sign JWT")
		return "", err
	}

	logrus.WithFields(logrus.Fields{
		"user_id": user.ID,
	}).Info("User logged in successfully")

	return signedToken, nil
}