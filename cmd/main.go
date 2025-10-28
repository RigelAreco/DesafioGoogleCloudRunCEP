package main

import (
	"log"
	"net/http"
	"os"

	"github.com/RigelAreco/GoogleCloudRunCEP/internal/handler"
	"github.com/RigelAreco/GoogleCloudRunCEP/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	// Obtenha a chave da API do ambiente
	weatherAPIKey := os.Getenv("dda3b817b9e44c1db44125919252810")
	if weatherAPIKey == "" {
		log.Fatal("Variável de ambiente WEATHER_API_KEY não foi definida.")
	}

	// Crie instâncias dos serviços
	zipCodeService := service.NewZipCodeService("https://viacep.com.br/ws")
	weatherService := service.NewWeatherService("https://api.weatherapi.com/v1", weatherAPIKey)

	// Crie o handler injetando os serviços
	weatherHandler := handler.NewWeatherHandler(zipCodeService, weatherService)

	// Configure o roteador
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/weather/{zipcode}", weatherHandler.GetWeatherByZipCode)

	log.Println("Servidor iniciado na porta :8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatalf("Erro ao iniciar o servidor: %v", err)
	}
}
