package service

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/beevik/etree"
	"github.com/sirupsen/logrus"
)

type CBRService struct{}

func NewCBRService() *CBRService {
	return &CBRService{}
}

func (s *CBRService) GetKeyRate(ctx context.Context) (float64, error) {
	soapBody := `<?xml version="1.0" encoding="utf-8"?>
	<soap12:Envelope xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
		<soap12:Body>
			<KeyRate xmlns="http://web.cbr.ru/">
				<fromDate>` + time.Now().AddDate(0, 0, -30).Format("2006-01-02") + `</fromDate>
				<ToDate>` + time.Now().Format("2006-01-02") + `</ToDate>
			</KeyRate>
		</soap12:Body>
	</soap12:Envelope>`

	req, err := http.NewRequestWithContext(
		ctx,
		"POST",
		"https://www.cbr.ru/DailyInfoWebServ/DailyInfo.asmx",
		bytes.NewBuffer([]byte(soapBody)),
	)
	if err != nil {
		return 0, err
	}

	req.Header.Set("Content-Type", "application/soap+xml; charset=utf-8")

	client := &http.Client{Timeout: 10 * time.Second}

	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, err
	}

	doc := etree.NewDocument()
	if err := doc.ReadFromBytes(raw); err != nil {
		return 0, err
	}

	rateElements := doc.FindElements("//*[local-name()='Rate']")
	if len(rateElements) == 0 {
		return 0, fmt.Errorf("rate not found")
	}

	rateStr := rateElements[len(rateElements)-1].Text()
	rate, err := strconv.ParseFloat(rateStr, 64)
	if err != nil {
		return 0, err
	}

	logrus.WithField("key_rate", rate).Info("CBR key rate fetched")

	return rate, nil
}