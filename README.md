# Brasil Consulta API

API REST em Go para consultas públicas de dados brasileiros, construída como uma camada simples e organizada sobre a **Brasil API**.

O projeto foi estruturado para servir como base de estudos, template inicial de backend em Go e ponto de partida para expor consultas padronizadas de **CEP, CEP v2, CNPJ, bancos, DDD e feriados nacionais**.

A especificação OpenAPI enviada descreve a **Brasil API**, com servidor base em `https://brasilapi.com.br/api`, recursos como CEP, CNPJ, bancos, DDD, feriados, FIPE, ISBN e outros, e foi usada como referência para modelar esta implementação em Go. fileciteturn1file0 fileciteturn1file3

## Objetivos do projeto

- Fornecer uma API em Go com estrutura limpa e fácil de evoluir.
- Centralizar consultas externas em um único client HTTP.
- Validar entradas antes de chamar o serviço externo.
- Retornar respostas JSON consistentes.
- Facilitar execução local e conteinerizada com Docker.

## Stack

- Go 1.23
- Biblioteca padrão do Go (`net/http`)
- Docker
- Docker Compose

## Estrutura

```text
brasil-consulta-api/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── config/
│   │   └── config.go
│   ├── handler/
│   │   ├── handler.go
│   │   └── middleware.go
│   ├── httpclient/
│   │   └── brasilapi_client.go
│   ├── model/
│   │   └── models.go
│   └── service/
│       └── consulta_service.go
├── Dockerfile
├── docker-compose.yml
├── go.mod
└── README.md
```

## Endpoints disponíveis

### Health check

```http
GET /health
```

### Consultar CEP

```http
GET /api/v1/cep/{cep}
```

Exemplo:

```bash
curl http://localhost:8080/api/v1/cep/60160150
```

### Consultar CEP com geolocalização

```http
GET /api/v1/cep-v2/{cep}
```

### Consultar CNPJ

```http
GET /api/v1/cnpj/{cnpj}
```

### Listar bancos

```http
GET /api/v1/banks
```

### Consultar banco por código

```http
GET /api/v1/banks/{code}
```

### Consultar DDD

```http
GET /api/v1/ddd/{ddd}
```

### Consultar feriados por ano

```http
GET /api/v1/holidays/{year}
```

## Como executar localmente

### Pré-requisitos

- Go 1.23+

### Rodando

```bash
go run ./cmd/api
```

Servidor padrão:

```text
http://localhost:8080
```

## Variáveis de ambiente

| Variável | Obrigatória | Default | Descrição |
|---|---:|---|---|
| `PORT` | não | `8080` | Porta da aplicação |
| `BRASIL_API_BASE_URL` | não | `https://brasilapi.com.br/api` | URL base do serviço externo |

## Como executar com Docker

### Build manual

```bash
docker build -t brasil-consulta-api .
```

### Run manual

```bash
docker run --rm -p 8080:8080 brasil-consulta-api
```

## Como executar com Docker Compose

```bash
docker compose up --build
```

## Exemplo de resposta

### `GET /api/v1/cep/01310930`

```json
{
  "cep": "01310-930",
  "state": "SP",
  "city": "São Paulo",
  "neighborhood": "Bela Vista",
  "street": "Avenida Paulista",
  "service": "opencep"
}
```

## Decisões de design

- **Camada `handler`**: recebe HTTP, valida parâmetros e responde JSON.
- **Camada `service`**: concentra os casos de uso de consulta.
- **Camada `httpclient`**: encapsula chamadas externas e tratamento de erro HTTP.
- **Camada `model`**: mantém contratos de entrada e saída.
- **`cmd/api`**: ponto de entrada da aplicação.

## Próximos passos recomendados

- Adicionar testes unitários.
- Gerar documentação Swagger da API própria.
- Implementar cache para endpoints mais consultados.
- Adicionar rate limiting.
- Expandir cobertura para FIPE, ISBN, IBGE e câmbio.
