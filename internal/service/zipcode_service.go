package service

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type ViaCEPResponse struct {
	Localidade string `json:"localidade"`
	Erro       bool   `json:"erro"`
}

type ZipCodeService struct {
	BaseURL string
}

func NewZipCodeService(baseURL string) *ZipCodeService {
	return &ZipCodeService{BaseURL: baseURL}
}

func (s *ZipCodeService) GetCityByZipCode(zipcode string) (string, error) {
	resp, err := http.Get(fmt.Sprintf("%s/%s/json/", s.BaseURL, zipcode))
	if err != nil {
		return "", fmt.Errorf("falha ao buscar CEP: %w", err)
	}
	defer resp.Body.Close()

	var viaCEPResponse ViaCEPResponse
	if err := json.NewDecoder(resp.Body).Decode(&viaCEPResponse); err != nil {
		return "", fmt.Errorf("falha ao decodificar resposta do ViaCEP: %w", err)
	}

	if viaCEPResponse.Erro || viaCEPResponse.Localidade == "" {
		return "", fmt.Errorf("não foi possível encontrar o CEP")
	}

	return viaCEPResponse.Localidade, nil
}
