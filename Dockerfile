FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /brasil-consulta-api ./cmd/api

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /brasil-consulta-api /usr/local/bin/brasil-consulta-api

EXPOSE 8080

ENV PORT=8080
ENV BRASIL_API_BASE_URL=https://brasilapi.com.br/api

ENTRYPOINT ["/usr/local/bin/brasil-consulta-api"]
