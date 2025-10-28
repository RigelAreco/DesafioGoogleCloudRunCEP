package service

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

type WeatherAPIResponse struct {
	Current struct {
		TempC float64 `json:"temp_c"`
	} `json:"current"`
}

type WeatherService struct {
	BaseURL string
	APIKey  string
}

func NewWeatherService(baseURL, apiKey string) *WeatherService {
	return &WeatherService{BaseURL: baseURL, APIKey: apiKey}
}

func (s *WeatherService) GetTemperatureByCity(city string) (float64, error) {
	// Codifica a cidade para ser segura em uma URL
	encodedCity := url.QueryEscape(city)
	requestURL := fmt.Sprintf("%s/current.json?key=%s&q=%s", s.BaseURL, s.APIKey, encodedCity)

	resp, err := http.Get(requestURL)
	if err != nil {
		return 0, fmt.Errorf("falha ao buscar clima: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("API de clima retornou status não-OK: %s", resp.Status)
	}

	var weatherResponse WeatherAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&weatherResponse); err != nil {
		return 0, fmt.Errorf("falha ao decodificar resposta da WeatherAPI: %w", err)
	}

	return weatherResponse.Current.TempC, nil
}
