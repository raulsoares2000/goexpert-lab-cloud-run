# Sistema de Consulta de Clima por CEP

![Status](https://img.shields.io/badge/status-conclu%C3%ADdo-brightgreen)
![Go Version](https://img.shields.io/badge/go-1.21%2B-blue)
![Docker](https://img.shields.io/badge/docker-^20.10-blue)

## 📝 Descrição do Projeto

Este projeto consiste em um sistema desenvolvido em **Go** que, a partir de um CEP (Código de Endereçamento Postal), identifica a cidade correspondente e retorna a temperatura atual do local em graus Celsius, Fahrenheit e Kelvin. A aplicação foi totalmente containerizada com Docker e implantada na nuvem utilizando o **Google Cloud Run**.

Este é um projeto acadêmico que abrange o ciclo completo de desenvolvimento de software, desde a concepção da lógica de negócio, criação de testes automatizados, até a containerização e o deploy em um ambiente de nuvem serveless.

## ✨ Funcionalidades

- **Consulta de Localização:** Utiliza a API [ViaCEP](https://viacep.com.br/) para obter o nome da cidade a partir de um CEP.
- **Consulta de Temperatura:** Utiliza a [WeatherAPI](https://www.weatherapi.com/) para obter a temperatura atual da cidade encontrada.
- **Conversão de Temperatura:** Calcula e retorna a temperatura nos formatos Celsius ($T_C$), Fahrenheit ($T_F$) e Kelvin ($T_K$).
- **Validação de CEP:** Garante que o CEP de entrada possua 8 dígitos numéricos.
- **Tratamento de Erros:** Fornece respostas HTTP claras para cenários de sucesso, CEP inválido ou CEP não encontrado.

## 🚀 Tecnologias Utilizadas

- **Linguagem:** Go (Golang)
- **Containerização:** Docker & Docker Compose
- **Plataforma de Nuvem:** Google Cloud Run
- **Testes:** Pacote `testing` nativo do Go

## ⚙️ Como Executar Localmente

Siga os passos abaixo para executar a aplicação no seu ambiente local.

### Pré-requisitos

- [**Go**](https://go.dev/doc/install) (versão 1.21 ou superior)
- [**Docker**](https://www.docker.com/products/docker-desktop/)
- [**Docker Compose**](https://docs.docker.com/compose/install/)

### Configuração

1. **Clone este repositório:**
   ```bash
   git clone https://github.com/raulsoares2000/goexpert-lab-cloud-run
   cd CloudRun
   ```

2. **Obtenha uma API Key:**
   É necessário uma chave da [WeatherAPI](https://www.weatherapi.com/). Crie uma conta gratuita para obter sua chave.

3. **Crie o arquivo de ambiente:**
   Acesse o arquivo chamado `.env` na raiz do projeto. Este arquivo guardará suas variáveis de ambiente de forma segura. Adicione sua chave da API a ele:
   ```env
   # .env
   WEATHER_API_KEY="SUA_CHAVE_DA_API_AQUI"
   ```

### Executando com Docker Compose

O `docker-compose` orquestra a construção da imagem Docker e a execução do container, injetando as variáveis de ambiente automaticamente.

```bash
docker-compose up --build
```

A aplicação estará disponível em `http://localhost:8080`.

## 🧪 Como Rodar os Testes

Para garantir a qualidade e o funcionamento correto da lógica de negócio, execute os testes automatizados com o seguinte comando:

```bash
go test -v ./...
```

Este comando irá executar todos os testes presentes no projeto e exibir um relatório detalhado no terminal.

## 📡 API Endpoints

A aplicação possui um único endpoint para consulta.

### `GET /weather`

Consulta a temperatura a partir de um CEP fornecido como query parameter.

**Parâmetros:**

| Nome | Tipo   | Descrição              | Obrigatório |
| :--- | :----- | :--------------------- | :---------- |
| `cep`  | string | CEP com 8 dígitos numéricos. | Sim         |

**Exemplos de Uso (usando `curl`):**

- **Requisição com Sucesso (HTTP 200):**

  ```bash
  curl -i http://localhost:8080/weather?cep=01001000
  ```

  **Resposta Esperada:**

  ```json
  {
      "temp_C": 21.0,
      "temp_F": 69.8,
      "temp_K": 294.0
  }
  ```

- **CEP com Formato Inválido (HTTP 422):**

  ```bash
  curl -i http://localhost:8080/weather?cep=12345
  ```

  **Resposta Esperada:**

  ```
  invalid zipcode
  ```

- **CEP Não Encontrado (HTTP 404):**

  ```bash
  curl -i http://localhost:8080/weather?cep=99999999
  ```

  **Resposta Esperada:**

  ```
  can not find zipcode
  ```

## ☁️ Deploy

A aplicação foi projetada para ser executada em um ambiente de nuvem serveless e está implantada no **Google Cloud Run**. O `Dockerfile` utiliza uma construção multi-estágio (`multi-stage build`) para gerar uma imagem Docker final mínima e segura, baseada em `scratch`.
Ao final do URL, insira o CEP desejado, conforme o exemplo:
`https://cloudrun-1013870831095.southamerica-east1.run.app/weather?cep=<CEP_AQUI>`

**URL da Aplicação:**

[**`https://cloudrun-1013870831095.southamerica-east1.run.app/weather?cep=`**](https://cloudrun-1013870831095.southamerica-east1.run.app/weather?cep=)