package handler

import (
	"CloudRun/internal/service" // Importa o pacote de serviço
	"encoding/json"
	"net/http"
	"os"
)

// WeatherHandler é a função que manipula a requisição para obter o clima.
func WeatherHandler(w http.ResponseWriter, r *http.Request) {
	// Acessa a chave da API a partir de uma variável de ambiente
	apiKey := os.Getenv("WEATHER_API_KEY")
	if apiKey == "" {
		http.Error(w, "API key not configured", http.StatusInternalServerError)
		return
	}

	// Extrai o parâmetro "cep" da URL da requisição.
	// Ex: http://localhost:8080/weather?cep=12345678
	cep := r.URL.Query().Get("cep")

	// Verifica se o parâmetro cep foi fornecido. Se não, retorna um erro.
	if cep == "" {
		http.Error(w, "cep is required", http.StatusBadRequest) // 400 Bad Request
		return
	}

	// Chama a função de validação do nosso pacote de serviço
	err := service.ValidateCEP(cep)
	if err != nil {
		// Se a validação retornar um erro, respondemos com o status 422
		http.Error(w, "invalid zipcode", http.StatusUnprocessableEntity) // 422 Unprocessable Entity
		return
	}

	// 1. Busca a cidade
	cidade, err := service.GetLocationByCEP(cep)
	if err != nil {
		// Verifica se o erro é "can not find zipcode"
		if err.Error() == "can not find zipcode" {
			http.Error(w, err.Error(), http.StatusNotFound) // 404
		} else {
			// Para outros tipos de erro (rede, etc.), podemos retornar um erro genérico
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	// 2. Busca a temperatura em Celsius
	tempC, err := service.GetWeatherByCity(cidade, apiKey)
	if err != nil {
		http.Error(w, "internal server error on weather search", http.StatusInternalServerError) // 500
		return
	}

	// 3. Calcula as outras temperaturas
	tempF := service.CalculateFahrenheit(tempC)
	tempK := service.CalculateKelvin(tempC)

	// 4. Monta o objeto de resposta
	response := service.WeatherOutput{
		TempC: tempC,
		TempF: tempF,
		TempK: tempK,
	}

	// 5. Define o cabeçalho da resposta como JSON
	w.Header().Set("Content-Type", "application/json")
	// Define o código de status como 200 OK
	w.WriteHeader(http.StatusOK)
	// Codifica a resposta para JSON e a envia
	json.NewEncoder(w).Encode(response)
}
