package services

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

type CurrentWeather struct {
	Temperature float64 `json:"temperature_2m"`
}

type WeatherResponse struct {
	Current CurrentWeather `json:"current"`
}

func GetWeather(ctx context.Context) (float64, error) {
	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		"https://api.open-meteo.com/v1/forecast?latitude=57.63&longitude=39.87&current=temperature_2m",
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
		return 0, errors.New("Ошибка получения погоды")
	}

	data, err := io.ReadAll(response.Body)
	if err != nil {
		return 0, err
	}

	var weather WeatherResponse
	err = json.Unmarshal(data, &weather)
	if err != nil {
		return 0, err
	}

	return weather.Current.Temperature, nil
}
