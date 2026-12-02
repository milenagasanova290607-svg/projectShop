package services

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

type CurrencyResponse struct {
	Date  string  `json:"date"`
	Base  string  `json:"base"`
	Quote string  `json:"quote"`
	Rate  float64 `json:"rate"`
}

func GetCurrencyRate(ctx context.Context) (float64, error) {
	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		"https://api.frankfurter.dev/v2/rate/rub/eur",
		nil,
	)

	if err != nil {
		return 0, err
	}

	response, err := http.DefaultClient.Do(request)

	if err != nil {
		return 0, err
	}

	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return 0, errors.New("Ошибка получения курса валют")
	}

	data, err := io.ReadAll(response.Body)
	if err != nil {
		return 0, err
	}
	var currency CurrencyResponse
	err = json.Unmarshal(data, &currency)
	if err != nil {
		return 0, err
	}
	if currency.Rate <= 0 {
		return 0, errors.New("Некорректный курс валют")
	}
	return currency.Rate, nil
}
