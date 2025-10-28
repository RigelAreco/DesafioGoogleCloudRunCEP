# ---- Build Stage ----
FROM golang:1.25.3-alpine AS builder

# Define o diretório de trabalho
WORKDIR /app

# Copia os arquivos de dependências
COPY go.mod go.sum ./

# Baixa as dependências
RUN go mod download

# Copia todo o código-fonte
COPY . .

# Compila a aplicação para um binário estático
# CGO_ENABLED=0 é importante para criar um binário que não depende de bibliotecas C
# -ldflags="-w -s" remove informações de debug para diminuir o tamanho
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o main ./cmd/main.go

# ---- Final Stage ----
FROM alpine:latest

WORKDIR /

# Copia o binário compilado do estágio de build
COPY --from=builder /app/main .

# Expõe a porta que a aplicação vai rodar
EXPOSE 8080

# Comando para executar a aplicação
ENTRYPOINT ["/main"]