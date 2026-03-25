FROM golang:1.23-alpine AS build

WORKDIR /app

# Copiar go.mod e go.sum primeiro para cache das dependências
COPY go.mod go.sum ./
RUN go mod download

# Copiar o resto do código
COPY . .

# Build da aplicação
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o /bin/service ./cmd/service

FROM alpine:3.20

# Adicionar certificados CA para HTTPS
RUN apk --no-cache add ca-certificates

WORKDIR /app

# Copiar o binário compilado
COPY --from=build /bin/service /app/service

# Copiar configurações se existirem
COPY --from=build /app/configs ./configs

EXPOSE 3000

CMD ["./service"]
