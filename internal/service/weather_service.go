package service

import (
	"encoding/json" // Pacote para codificar e decodificar JSON
	"errors"
	"fmt"
	"io"       // Pacote para operações de I/O (leitura e escrita)
	"net/http" // Pacote para fazer requisições HTTP
	"net/url"
	"unicode"
)

// ViaCEPResponse é a estrutura que representa o JSON retornado pela API ViaCEP.
// Usamos tags `json:"..."` para mapear os campos do JSON para os campos da nossa struct.
type ViaCEPResponse struct {
	Localidade string `json:"localidade"`
	Erro       string `json:"erro"` // ViaCEP retorna {"erro": true} para CEPs não encontrados
}

// WeatherAPIResponse é a estrutura para decodificar a resposta da WeatherAPI.
// Note que a estrutura é aninhada, assim como o JSON da API.
type WeatherAPIResponse struct {
	Current struct {
		TempC float64 `json:"temp_c"`
	} `json:"current"`
}

// WeatherOutput é a estrutura final da resposta da nossa API.
type WeatherOutput struct {
	TempC float64 `json:"temp_C"`
	TempF float64 `json:"temp_F"`
	TempK float64 `json:"temp_K"`
}

// GetLocationByCEP busca a localização (cidade) de um CEP usando a API ViaCEP.
func GetLocationByCEP(cep string) (string, error) {
	// 1. Monta a URL para a requisição GET
	url := fmt.Sprintf("https://viacep.com.br/ws/%s/json/", cep)

	// 2. Faz a requisição HTTP GET para a URL da ViaCEP
	resp, err := http.Get(url)
	if err != nil {
		// Se houver um erro de rede (ex: sem internet), retorna um erro.
		return "", errors.New("error fetching zipcode from ViaCEP")
	}
	// Garante que o corpo da resposta será fechado ao final da função
	defer resp.Body.Close()

	// 3. Lê o corpo da resposta
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", errors.New("error reading ViaCEP response body")
	}

	// 4. Decodifica (Unmarshal) o JSON para a nossa struct ViaCEPResponse
	var viaCEPData ViaCEPResponse
	err = json.Unmarshal(body, &viaCEPData)
	if err != nil {
		return "", errors.New("error unmarshalling ViaCEP response")
	}

	// 5. Verifica se o CEP não foi encontrado (conforme a resposta da ViaCEP)
	if viaCEPData.Erro == "true" {
		return "", errors.New("can not find zipcode")
	}

	// 6. Retorna o nome da cidade e nenhum erro (nil)
	return viaCEPData.Localidade, nil
}

// GetWeatherByCity busca a temperatura em Celsius para uma cidade usando a WeatherAPI.
func GetWeatherByCity(city, apiKey string) (float64, error) {
	// A função url.QueryEscape garante que caracteres especiais na cidade (como espaços ou acentos)
	// sejam codificados corretamente para a URL. Ex: "São Paulo" -> "S%C3%A3o%20Paulo"
	encodedCity := url.QueryEscape(city)

	url := fmt.Sprintf("http://api.weatherapi.com/v1/current.json?key=%s&q=%s", apiKey, encodedCity)

	resp, err := http.Get(url)
	if err != nil {
		return 0, errors.New("error fetching weather from WeatherAPI")
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, errors.New("error reading WeatherAPI response body")
	}

	var weatherData WeatherAPIResponse
	err = json.Unmarshal(body, &weatherData)
	if err != nil {
		return 0, errors.New("error unmarshalling WeatherAPI response")
	}

	return weatherData.Current.TempC, nil
}

// CalculateFahrenheit converte Celsius para Fahrenheit.
func CalculateFahrenheit(celsius float64) float64 {
	return celsius*1.8 + 32
}

// CalculateKelvin converte Celsius para Kelvin.
func CalculateKelvin(celsius float64) float64 {
	return celsius + 273
}

// ValidateCEP verifica se a string do CEP tem 8 dígitos numéricos.
func ValidateCEP(cep string) error {
	// 1. Verifica se o CEP tem exatamente 8 caracteres.
	if len(cep) != 8 {
		return errors.New("invalid zipcode format")
	}

	// 2. Verifica se todos os caracteres são dígitos.
	for _, char := range cep {
		if !unicode.IsDigit(char) {
			return errors.New("invalid zipcode format")
		}
	}

	// Se passou em todas as validações, retorna nil (sem erro).
	return nil
}
