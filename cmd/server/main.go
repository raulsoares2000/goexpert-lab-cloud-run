package main

import (
	"CloudRun/internal/handler" // Importa nosso pacote handler
	"fmt"
	"net/http"
)

func main() {
	// Define que a função WeatherHandler do nosso pacote handler
	// será responsável por todas as requisições que chegarem no caminho "/weather"
	http.HandleFunc("/weather", handler.WeatherHandler)

	fmt.Println("Servidor iniciado na porta 8080")
	fmt.Println("Acesse http://localhost:8080/weather?cep=SEU_CEP_AQUI para testar")

	// Inicia um servidor HTTP na porta 8080
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Erro ao iniciar o servidor: %s\n", err)
	}
}
