package handler

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// --- Mocks ---

type MockZipCodeService struct {
	mock.Mock
}

func (m *MockZipCodeService) GetCityByZipCode(zipcode string) (string, error) {
	args := m.Called(zipcode)
	return args.String(0), args.Error(1)
}

type MockWeatherService struct {
	mock.Mock
}

func (m *MockWeatherService) GetTemperatureByCity(city string) (float64, error) {
	args := m.Called(city)
	// Precisamos fazer uma conversão de tipo aqui
	return args.Get(0).(float64), args.Error(1)
}

// --- Testes ---

func TestGetWeatherByZipCode_Success(t *testing.T) {
	// Setup
	mockZipService := new(MockZipCodeService)
	mockWeatherService := new(MockWeatherService)
	handler := NewWeatherHandler(mockZipService, mockWeatherService)

	zipcode := "01001000"
	city := "São Paulo"
	tempC := 25.0

	mockZipService.On("GetCityByZipCode", zipcode).Return(city, nil)
	mockWeatherService.On("GetTemperatureByCity", city).Return(tempC, nil)

	req := httptest.NewRequest("GET", "/weather/"+zipcode, nil)
	rr := httptest.NewRecorder()

	// Adiciona o contexto do Chi para o URL param
	r := chi.NewRouter()
	r.Get("/weather/{zipcode}", handler.GetWeatherByZipCode)
	r.ServeHTTP(rr, req)

	// Asserts
	assert.Equal(t, http.StatusOK, rr.Code)
	expectedBody := `{"temp_C":25,"temp_F":77,"temp_K":298}` + "\n"
	assert.JSONEq(t, expectedBody, rr.Body.String())
	mockZipService.AssertExpectations(t)
	mockWeatherService.AssertExpectations(t)
}

func TestGetWeatherByZipCode_InvalidZipCode(t *testing.T) {
	handler := NewWeatherHandler(nil, nil)
	req := httptest.NewRequest("GET", "/weather/123", nil) // CEP inválido
	rr := httptest.NewRecorder()

	r := chi.NewRouter()
	r.Get("/weather/{zipcode}", handler.GetWeatherByZipCode)
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusUnprocessableEntity, rr.Code)
	assert.Equal(t, "invalid zipcode\n", rr.Body.String())
}

func TestGetWeatherByZipCode_ZipCodeNotFound(t *testing.T) {
	mockZipService := new(MockZipCodeService)
	handler := NewWeatherHandler(mockZipService, nil)

	zipcode := "99999999"
	mockZipService.On("GetCityByZipCode", zipcode).Return("", errors.New("not found"))

	req := httptest.NewRequest("GET", "/weather/"+zipcode, nil)
	rr := httptest.NewRecorder()

	r := chi.NewRouter()
	r.Get("/weather/{zipcode}", handler.GetWeatherByZipCode)
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusNotFound, rr.Code)
	assert.Equal(t, "can not find zipcode\n", rr.Body.String())
	mockZipService.AssertExpectations(t)
}
