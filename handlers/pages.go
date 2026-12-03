package handlers

import (
	"context"
	"html/template"
	"log"
	"net/http"
	"time"

	"projectShop/auth"
	"projectShop/services"

	"projectShop/templates"
)

type APIResult struct {
	Value float64
	Err   error
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	log.Println(r.Method, r.URL.Path)

	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	user, err := auth.GetCurrentUser(r)

	ctx, cancel := context.WithTimeout(r.Context(), 7*time.Second)
	defer cancel()

	currencyChan := make(chan APIResult)
	weatherChan := make(chan APIResult)

	go func() {
		rate, err := services.GetCurrencyRate(ctx)

		currencyChan <- APIResult{
			Value: rate,
			Err:   err,
		}
	}()

	go func() {
		temperature, err := services.GetWeather(ctx)

		weatherChan <- APIResult{
			Value: temperature,
			Err:   err,
		}
	}()

	currencyResult := <-currencyChan
	weatherResult := <-weatherChan

	rate := currencyResult.Value
	rateErr := currencyResult.Err

	temperature := weatherResult.Value
	weatherErr := weatherResult.Err

	if rateErr != nil {
		log.Println("Ошибка получения курса валют:", rateErr)
	}

	if weatherErr != nil {
		log.Println("Ошибка получения погоды:", weatherErr)
	}

	var recommendation string

	if temperature < 0 {
		recommendation = "Рекомендуем тёплые свитеры и толстовки"
	} else if temperature < 15 {
		recommendation = "Рекомендуем худи и лонгсливы"
	} else {
		recommendation = "Рекомендуем футболки и лёгкую одежду"
	}

	data := struct {
		LoggedIn          bool
		Name              string
		Role              string
		CurrencyAvailable bool
		CurrencyRate      float64
		ConvertedPrice    float64
		WeatherAvailable  bool
		Temperature       float64
		Recommendation    string
	}{
		LoggedIn:          err == nil,
		Name:              user.Name,
		Role:              user.Role,
		CurrencyAvailable: rateErr == nil,
		CurrencyRate:      rate,
		ConvertedPrice:    1000 * rate,
		WeatherAvailable:  weatherErr == nil,
		Temperature:       temperature,
		Recommendation:    recommendation,
	}

	tmpl, err := template.ParseFS(templates.Files, "home.html")
	if err != nil {
		http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		log.Println("Ошибка выполнения шаблона:", err)
	}
}
