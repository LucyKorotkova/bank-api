package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"bank-api/internal/handler"
	"bank-api/internal/middleware"
	"bank-api/internal/repository"
	"bank-api/internal/service"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	_ "github.com/lib/pq"
)

func main() {

	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})
	logrus.SetLevel(logrus.InfoLevel)


	if err := godotenv.Load(); err != nil {
		logrus.Warn("No .env file found")
	}


	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		logrus.Fatal("Failed to open database:", err)
	}

	if err := db.Ping(); err != nil {
		logrus.Fatal("Database connection failed:", err)
	}

	logrus.Info("Database connected successfully")


	userRepo := repository.NewUserRepository(db)
	accountRepo := repository.NewAccountRepository(db)
	transferRepo := repository.NewTransferRepository(db)
	cardRepo := repository.NewCardRepository(db)
	creditRepo := repository.NewCreditRepository(db)
	service.StartScheduler(creditRepo)


	authService := service.NewAuthService(userRepo)
	accountService := service.NewAccountService(accountRepo)
	emailService := service.NewEmailService()
	transferService := service.NewTransferService(transferRepo, accountRepo, emailService)
	cardService := service.NewCardService(cardRepo, accountRepo)
	cbrService := service.NewCBRService()
	creditService := service.NewCreditService(creditRepo)


	authHandler := handler.NewAuthHandler(authService)
	accountHandler := handler.NewAccountHandler(accountService)
	transferHandler := handler.NewTransferHandler(transferService)
	cardHandler := handler.NewCardHandler(cardService)
	rateHandler := handler.NewRateHandler(cbrService)
	creditHandler := handler.NewCreditHandler(creditService)


	r := mux.NewRouter()


	r.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}).Methods("GET")


	r.HandleFunc("/register", authHandler.Register).Methods("POST")
	r.HandleFunc("/login", authHandler.Login).Methods("POST")
	r.HandleFunc("/rate", rateHandler.GetRate).Methods("GET")


	protected := r.PathPrefix("/").Subrouter()
	protected.Use(middleware.AuthMiddleware)

	protected.HandleFunc("/me", authHandler.Me).Methods("GET")
	protected.HandleFunc("/accounts", accountHandler.CreateAccount).Methods("POST")
	protected.HandleFunc("/accounts", accountHandler.GetUserAccounts).Methods("GET")
	protected.HandleFunc("/transfer", transferHandler.Transfer).Methods("POST")
	protected.HandleFunc("/cards", cardHandler.CreateCard).Methods("POST")
	protected.HandleFunc("/credits", creditHandler.CreateCredit).Methods("POST")


	srv := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	go func() {
		logrus.Info("Server started on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logrus.Fatal(err)
		}
	}()


	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logrus.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logrus.Fatal("Server forced to shutdown:", err)
	}

	logrus.Info("Server exited properly")
}