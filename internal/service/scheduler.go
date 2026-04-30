package service

import (
	"log"
	"time"

	"bank-api/internal/repository"
)

func StartScheduler(repo *repository.CreditRepository) {

	go func() {

		for {

			schedules, err := repo.GetDuePayments()
			if err != nil {
				log.Println("Scheduler error:", err)
				time.Sleep(12 * time.Hour)
				continue
			}

			for _, s := range schedules {
				err := repo.MarkAsPaid(s.ID)
				if err != nil {
					log.Println("Failed to mark payment:", err)
				}
			}

			time.Sleep(12 * time.Hour)
		}
	}()
}