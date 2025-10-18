package service

import (
	"testing"
)

// TestValidateCEP testa a função de validação de CEP.
func TestValidateCEP(t *testing.T) {
	// t.Run nos permite criar sub-testes, o que organiza bem os resultados.
	t.Run("should return no error for a valid CEP", func(t *testing.T) {
		cep := "01001000"
		err := ValidateCEP(cep)
		if err != nil {
			t.Errorf("Expected no error for valid CEP, but got %v", err)
		}
	})

	t.Run("should return error for CEP with less than 8 digits", func(t *testing.T) {
		cep := "12345"
		err := ValidateCEP(cep)
		if err == nil {
			t.Errorf("Expected an error for short CEP, but got none")
		}
	})

	t.Run("should return error for CEP with more than 8 digits", func(t *testing.T) {
		cep := "123456789"
		err := ValidateCEP(cep)
		if err == nil {
			t.Errorf("Expected an error for long CEP, but got none")
		}
	})

	t.Run("should return error for CEP with non-digit characters", func(t *testing.T) {
		cep := "0100100a"
		err := ValidateCEP(cep)
		if err == nil {
			t.Errorf("Expected an error for CEP with letters, but got none")
		}
	})
}

// TestCalculateFahrenheit testa a conversão para Fahrenheit.
func TestCalculateFahrenheit(t *testing.T) {
	tempC := 25.0
	expectedTempF := 77.0 // 25 * 1.8 + 32 = 77
	actualTempF := CalculateFahrenheit(tempC)

	if actualTempF != expectedTempF {
		t.Errorf("Expected %.2f°F, but got %.2f°F", expectedTempF, actualTempF)
	}
}

// TestCalculateKelvin testa a conversão para Kelvin.
func TestCalculateKelvin(t *testing.T) {
	tempC := 25.0
	expectedTempK := 298.0 // 25 + 273 = 298
	actualTempK := CalculateKelvin(tempC)

	if actualTempK != expectedTempK {
		t.Errorf("Expected %.2f°K, but got %.2f°K", expectedTempK, actualTempK)
	}
}
