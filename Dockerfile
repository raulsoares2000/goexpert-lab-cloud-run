# ---- Estágio 1: Build ----
# Usamos uma imagem oficial do Go como base para compilar nossa aplicação.
# A tag 'alpine' se refere a uma versão mínima do Linux, o que acelera o download.
FROM golang:1.25-alpine AS builder

# Define o diretório de trabalho dentro do container.
WORKDIR /app


# Instala os certificados raiz para que as conexões HTTPS funcionem.
RUN apk add --no-cache ca-certificates

# Copia os arquivos de gerenciamento de dependências primeiro.
# Isso aproveita o cache do Docker: se o go.mod/sum não mudar,
# o Docker não baixa as dependências de novo, acelerando o build.
COPY go.mod ./
RUN go mod download

# Copia todo o resto do código-fonte para dentro do container.
COPY . .

# Compila o nosso código.
# CGO_ENABLED=0 desabilita o CGO, necessário para criar um executável estático.
# -o /bin/app diz ao compilador para criar um arquivo chamado 'app' no diretório /bin.
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/app ./cmd/server

# ---- Estágio 2: Final ----
# Começamos uma nova imagem do zero, muito menor e mais segura.
# 'scratch' é uma imagem vazia do Docker, a menor possível.
FROM scratch

# Copia os certificados que instalamos no estágio 'builder'.
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copia apenas o executável compilado do estágio 'builder'.
# Isso é tudo o que precisamos para rodar nossa aplicação!
COPY --from=builder /bin/app /app

# Expõe a porta 8080 para que o container possa receber tráfego nela.
EXPOSE 8080

# Define o comando que será executado quando o container iniciar.
ENTRYPOINT ["/app"]