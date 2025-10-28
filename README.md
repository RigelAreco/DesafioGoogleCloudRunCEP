# Desafio Go Cloud Run - Clima por CEP

Este projeto é uma API em Go que, ao receber um CEP brasileiro válido, retorna a temperatura atual da cidade correspondente em Celsius, Fahrenheit e Kelvin. A aplicação é projetada para ser implantada no Google Cloud Run.

## Funcionalidades

-   Recebe um CEP de 8 dígitos como parâmetro na URL.
-   Valida o formato do CEP.
-   Utiliza a API [ViaCEP](https://viacep.com.br/) para obter o nome da cidade.
-   Utiliza a API [WeatherAPI](https://www.weatherapi.com/) para obter a temperatura atual.
-   Retorna as temperaturas em um JSON formatado.
-   Trata erros de CEP inválido e não encontrado.

---

## 🚀 Como Executar Localmente (com Docker)

### Pré-requisitos

-   [Docker](https://www.docker.com/get-started) e [Docker Compose](https://docs.docker.com/compose/install/) instalados.
-   Uma chave de API da [WeatherAPI](https://www.weatherapi.com/signup.aspx). O plano gratuito é suficiente.

### Configuração

1.  **Clone o repositório:**
    ```sh
    git clone <URL_DO_SEU_REPOSITORIO>
    cd DesafioGoogleCloudRunCEP
    ```

2.  **Crie um arquivo de ambiente:**
    Crie um arquivo chamado `.env` na raiz do projeto e adicione sua chave da WeatherAPI:
    ```
    WEATHER_API_KEY=SUA_CHAVE_AQUI
    ```

3.  **Inicie a aplicação:**
    Use o Docker Compose para construir a imagem e iniciar o container.
    ```sh
    docker-compose up --build
    ```

A API estará disponível em `http://localhost:8080`.

---

## 🧪 Como Executar os Testes

Para rodar os testes unitários, execute o seguinte comando na raiz do projeto:

```sh
go test ./...
```

---

## 📖 Uso da API

### Endpoint

`GET /weather/{zipcode}`

### Parâmetros

-   `zipcode` (string, obrigatório): Um CEP brasileiro com 8 dígitos (sem hífen).

### Respostas

-   **Sucesso (200 OK):**
    ```json
    {
        "temp_C": 25.0,
        "temp_F": 77.0,
        "temp_K": 298.0
    }
    ```

-   **CEP com formato inválido (422 Unprocessable Entity):**
    ```
    invalid zipcode
    ```

-   **CEP não encontrado (404 Not Found):**
    ```
    can not find zipcode
    ```

### Exemplo de Uso com cURL

```sh
# CEP de São Paulo
curl http://localhost:8080/weather/01001000

# CEP inválido
curl -i http://localhost:8080/weather/12345

# CEP não existente
curl -i http://localhost:8080/weather/99999999
```