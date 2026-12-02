package services

import (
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

func GetWeather() (float64, error) {
	response, err := http.Get("https://api.open-meteo.com/v1/forecast?latitude=57.63&longitude=39.87&current=temperature_2m")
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
