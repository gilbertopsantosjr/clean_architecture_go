# Order System - Clean Architecture Go

Sistema de gerenciamento de pedidos (orders) desenvolvido com Go seguindo os princípios de Clean Architecture.

## Funcionalidades

- **Criar Order**: Criação de pedidos com cálculo automático do preço final
- **Listar Orders**: Listagem de todos os pedidos cadastrados

## Serviços Disponíveis

### REST API
- **Porta**: `8000`
- **Endpoints**:
  - `POST /order` - Criar um novo pedido
  - `GET /order` - Listar todos os pedidos

### gRPC Service
- **Porta**: `50051`
- **Métodos**:
  - `CreateOrder` - Criar um novo pedido
  - `ListOrders` - Listar todos os pedidos

### GraphQL API
- **Porta**: `8080`
- **Playground**: `http://localhost:8080/`
- **Endpoint**: `http://localhost:8080/query`
- **Queries/Mutations**:
  - `mutation createOrder` - Criar um novo pedido
  - `query listOrders` - Listar todos os pedidos

## Pré-requisitos

- Go 1.19 ou superior
- Docker e Docker Compose
- MySQL Client (opcional)

## Configuração

### Variáveis de Ambiente

Crie um arquivo `.env` na raiz do projeto com as seguintes variáveis:

```env
DB_DRIVER=mysql
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=root
DB_NAME=orders
WEB_SERVER_PORT=:8000
GRPC_SERVER_PORT=50051
GRAPHQL_SERVER_PORT=:8080
```

## Como Executar

### 1. Subir os serviços com Docker Compose

```bash
docker compose up -d
```

Isso irá subir:
- MySQL na porta 3306
- RabbitMQ na porta 5672 (management na porta 15672)

### 2. Executar migrações

As migrações serão executadas automaticamente quando o MySQL for iniciado pela primeira vez, pois o arquivo SQL está montado em `/docker-entrypoint-initdb.d`.

Caso precise executar manualmente:

```bash
mysql -h localhost -u root -proot orders < migrations/001_create_orders_table.sql
```

### 3. Instalar dependências do Go

```bash
go mod download
```

### 4. Gerar código Wire (dependency injection)

```bash
cd cmd/ordersystem
go generate
```

### 5. Regenerar código gRPC (se necessário)

Se você modificou o arquivo `.proto`, é necessário regenerar o código:

```bash
protoc --go_out=. --go-grpc_out=. internal/infra/grpc/protofiles/order.proto
```

### 6. Regenerar código GraphQL (se necessário)

Se você modificou o schema GraphQL:

```bash
go run github.com/99designs/gqlgen generate
```

### 7. Executar a aplicação

```bash
cd cmd/ordersystem
go run main.go wire_gen.go
```

Ou da raiz do projeto:

```bash
go run cmd/ordersystem/main.go cmd/ordersystem/wire_gen.go
```

## Testando os Endpoints

### REST API

#### Criar Order
```bash
curl -X POST http://localhost:8000/order \
  -H "Content-Type: application/json" \
  -d '{
    "id": "order-123",
    "price": 100.5,
    "tax": 10.0
  }'
```

#### Listar Orders
```bash
curl http://localhost:8000/order
```

### GraphQL

Acesse `http://localhost:8080/` para usar o GraphQL Playground.

#### Criar Order
```graphql
mutation {
  createOrder(input: {
    id: "order-123"
    Price: 100.5
    Tax: 10.0
  }) {
    id
    Price
    Tax
    FinalPrice
  }
}
```

#### Listar Orders
```graphql
query {
  listOrders {
    id
    Price
    Tax
    FinalPrice
  }
}
```

### gRPC

Para testar o gRPC, você pode usar ferramentas como `grpcurl` ou criar um cliente em Go.

Exemplo com `grpcurl`:

```bash
# Instalar grpcurl se necessário
# go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest

# Listar serviços
grpcurl -plaintext localhost:50051 list

# Chamar CreateOrder
grpcurl -plaintext -d '{
  "id": "order-123",
  "price": 100.5,
  "tax": 10.0
}' localhost:50051 pb.OrderService/CreateOrder

# Chamar ListOrders
grpcurl -plaintext localhost:50051 pb.OrderService/ListOrders
```

## Arquivos HTTP

Você pode usar o arquivo `api/create_order.http` com a extensão REST Client do VS Code para testar os endpoints REST diretamente.

## Estrutura do Projeto

```
.
├── api/                    # Arquivos HTTP para testes
├── cmd/                    # Entry points da aplicação
│   └── ordersystem/       # Aplicação principal
├── configs/               # Configurações
├── internal/              # Código interno da aplicação
│   ├── entity/           # Entidades de domínio
│   ├── event/            # Eventos de domínio
│   ├── infra/            # Implementações de infraestrutura
│   │   ├── database/     # Repositório
│   │   ├── graph/        # GraphQL
│   │   ├── grpc/         # gRPC
│   │   └── web/          # HTTP REST
│   └── usecase/          # Casos de uso
├── migrations/           # Migrações do banco de dados
├── pkg/                  # Pacotes compartilhados
│   └── events/           # Sistema de eventos
├── docker-compose.yaml   # Configuração Docker
└── README.md            # Este arquivo
```

## Portas dos Serviços

| Serviço | Porta |
|---------|-------|
| REST API | 8000 |
| gRPC | 50051 |
| GraphQL | 8080 |
| MySQL | 3306 |
| RabbitMQ | 5672 |
| RabbitMQ Management | 15672 |

## Observações

- O banco de dados MySQL é criado automaticamente pelo Docker Compose
- As migrações são executadas automaticamente na primeira inicialização
- O RabbitMQ é usado para processamento assíncrono de eventos
- A aplicação utiliza Wire para injeção de dependências

## Desenvolvimento

### Executar testes

```bash
go test ./...
```

### Limpar containers Docker

```bash
docker compose down -v
```

Isso remove os containers e os volumes, incluindo os dados do banco.

