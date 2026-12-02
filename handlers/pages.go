package handlers

import (
	"html/template"
	"log"
	"net/http"

	"projectShop/auth"
	"projectShop/services"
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

	rate, rateErr := services.GetCurrencyRate()
	if rateErr != nil {
		log.Println("Ошибка получения курса валют:", rateErr)
	}

	temperature, weatherErr := services.GetWeather()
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

	tmpl, err := template.ParseFiles("templates/home.html")
	if err != nil {
		http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
		return
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		log.Println("Ошибка выполнения шаблона:", err)
	}
}
