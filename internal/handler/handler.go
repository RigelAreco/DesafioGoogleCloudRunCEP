package handler

import (
	"encoding/json"
	"net/http"
	"regexp"

	"github.com/go-chi/chi/v5"
)

// Interfaces para os serviços para facilitar os testes (mocking)
type ZipCodeServiceInterface interface {
	GetCityByZipCode(zipcode string) (string, error)
}

type WeatherServiceInterface interface {
	GetTemperatureByCity(city string) (float64, error)
}

type WeatherHandler struct {
	ZipCodeService ZipCodeServiceInterface
	WeatherService WeatherServiceInterface
}

type WeatherResponse struct {
	TempC float64 `json:"temp_C"`
	TempF float64 `json:"temp_F"`
	TempK float64 `json:"temp_K"`
}

func NewWeatherHandler(zipCodeService ZipCodeServiceInterface, weatherService WeatherServiceInterface) *WeatherHandler {
	return &WeatherHandler{
		ZipCodeService: zipCodeService,
		WeatherService: weatherService,
	}
}

func (h *WeatherHandler) GetWeatherByZipCode(w http.ResponseWriter, r *http.Request) {
	zipcode := chi.URLParam(r, "zipcode")

	// Valida o formato do CEP
	if !isValidZipCode(zipcode) {
		http.Error(w, "invalid zipcode", http.StatusUnprocessableEntity) // 422
		return
	}

	// Busca a cidade pelo CEP
	city, err := h.ZipCodeService.GetCityByZipCode(zipcode)
	if err != nil {
		http.Error(w, "can not find zipcode", http.StatusNotFound) // 404
		return
	}

	// Busca a temperatura pela cidade
	tempC, err := h.WeatherService.GetTemperatureByCity(city)
	if err != nil {
		// Se a API de clima falhar, é um erro interno do servidor
		http.Error(w, "could not fetch weather data", http.StatusInternalServerError)
		return
	}

	// Calcula as outras temperaturas
	tempF := tempC*1.8 + 32
	tempK := tempC + 273

	// Prepara e envia a resposta
	response := WeatherResponse{
		TempC: tempC,
		TempF: tempF,
		TempK: tempK,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// isValidZipCode verifica se a string contém exatamente 8 dígitos.
func isValidZipCode(zipcode string) bool {
	match, _ := regexp.MatchString(`^\d{8}$`, zipcode)
	return match
}
