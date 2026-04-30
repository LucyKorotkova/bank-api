package service

import (
	"math/rand"
	"strconv"
	"time"
)

func generateCardNumber() string {
	rand.Seed(time.Now().UnixNano())

	base := "400000" // банковский BIN

	for len(base) < 15 {
		base += strconv.Itoa(rand.Intn(10))
	}

	sum := 0
	alternate := true

	for i := len(base) - 1; i >= 0; i-- {
		digit := int(base[i] - '0')

		if alternate {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}

		sum += digit
		alternate = !alternate
	}

	checkDigit := (10 - (sum % 10)) % 10

	return base + strconv.Itoa(checkDigit)
}