
# Rank

Instruções para executar o projeto.

## Pré-requisitos

- [Docker](https://docs.docker.com/get-docker/)
- [Docker Compose](https://docs.docker.com/compose/install/)

## Execução

Na raiz do projeto:

```sh
docker-compose up -d --build
// ou
make up
```

**IMPORTANTE:** Os serviços correspondentes à aplicação demoram um pouco para executar corretamente no começo, uma vez que o RabbitMQ necessita de mais tempo para inicializar e os serviços fazerem a conexão corretamente

## Serviços

| Serviço    | Descrição              | Acesso / Portas |
|-----------|------------------------|------------------|
| **traefik**  | Proxy reverso / dashboard | Dashboard: http://localhost:8080 |
| **orders**   | API de pedidos            | http://localhost/orders (via Traefik na porta 80) |
| **consumer** | Consumidor RabbitMQ       | (interno) |
| **rabbitmq** | Message broker            | AMQP: `5672` — Management: http://localhost:15672 (user: `user`, senha: `password`) |
| **mongo**    | Banco de dados            | `localhost:27017` (admin/admin) |

## Parar os containers

```sh
docker-compose down
```

Para remover também volumes:

```sh
docker-compose down -v
```

## Variáveis de ambiente (nos serviços)

- **orders** e **consumer**: `MONGO_URI`, `RABBITMQ_URL` (já configuradas no `docker-compose.yml` para o ambiente em rede Docker).

## Stack

| Categoria | Tecnologia |
|-----------|------------|
| **Linguagem** | Go 1.23 |
| **Framework HTTP** | [Gin](https://github.com/gin-gonic/gin) |
| **Banco de dados** | [MongoDB](https://www.mongodb.com/) |
| **Message broker** | [RabbitMQ](https://www.rabbitmq.com/) |
| **Proxy reverso** | [Traefik](https://traefik.io/) |
| **Containerização** | Docker / Docker Compose |

### Principais bibliotecas Go

- **gin-gonic/gin** — API REST
- **mongo-driver** — Conexão com MongoDB
- **streadway/amqp** — Cliente RabbitMQ
- **stretchr/testify** — Assertions para testes
- **uber-go/mock** — Mocks para testes unitários

## Estratégia de escalabilidade

A arquitetura atual (microserviços, filas assíncronas e Traefik como proxy reverso) favorece a escalabilidade. Estratégias recomendadas:

### Traefik (proxy reverso)

O **Traefik** detecta automaticamente os containers Docker e faz load balancing entre as réplicas do serviço **orders**. Ao escalar com `--scale orders=N`, o Traefik distribui as requisições HTTP entre os N containers sem configuração adicional — utiliza o provider Docker e o load balancer integrado (round-robin por padrão).

Para produção, considerar:
- **Health checks**: configurar `healthcheck` nos serviços e usar middlewares de retry no Traefik.
- **Circuit breaker**: habilitar middlewares para isolar falhas em réplicas.
- **Rate limiting**: limitar requisições por IP ou por rota para proteger os backends.

### Escala horizontal dos serviços

```sh
docker-compose up -d --scale orders=3 --scale consumer=2
```

- **orders**: o Traefik balanceia automaticamente o tráfego entre as réplicas.
- **consumer**: o RabbitMQ distribui mensagens entre os consumers por round-robin nas filas.

### Banco de dados (MongoDB)

- **Replica Set**: em produção, usar MongoDB em Replica Set para leitura distribuída e alta disponibilidade.
- **Sharding**: se o volume de dados crescer, considerar sharding por critério de domínio (ex.: `customer_id`) para distribuir a carga.

### Message broker (RabbitMQ)

- **Clustering**: cluster com múltiplos nós para alta disponibilidade.
- **Mirrored queues**: filas espelhadas para redundância.
- **Prefetch**: ajustar `prefetch_count` nos consumers conforme o volume e o tempo de processamento das mensagens.

### Infraestrutura

- **Orquestração**: migrar para Kubernetes ou Docker Swarm permite auto-scaling (HPA) e melhor gerenciamento de recursos.
- **Métricas**: integrar Prometheus + Grafana para monitorar CPU, memória, latência e throughput — o Traefik expõe métricas nativamente.

## Arquitetura hexagonal — Ports e Adapters

O projeto segue a arquitetura hexagonal, separando domínio, casos de uso e infraestrutura. O mapeamento é o seguinte:

### Domínio (core)

| Arquivo        | Responsabilidade                          |
|----------------|-------------------------------------------|
| `pkg/order/order.go` | Entidade `Order` e constantes de status   |

### Ports (interfaces — contratos)

**Ports de entrada (driving)** — definem o que a aplicação expõe:

| Port          | Arquivo              | Descrição                                      |
|---------------|----------------------|------------------------------------------------|
| `OrderService`| `order_service.go`   | Interface de casos de uso (Create, Get, Update, Delete) |

**Ports de saída (driven)** — definem dependências externas que o núcleo precisa:

| Port             | Arquivo              | Descrição                          |
|------------------|----------------------|------------------------------------|
| `OrderRepository`| `order_repository.go`| Contrato de persistência de pedidos|

> **Observação:** A publicação de mensagens (RabbitMQ) está hoje no controller. Uma evolução seria extrair um port `MessagePublisher` e injetá-lo no service, mantendo o core independente da infraestrutura de mensageria.

### Adapters (implementações)

**Adapters de entrada (driving)** — como o mundo externo acessa a aplicação:

| Adapter            | Arquivo                 | Descrição                                                  |
|--------------------|-------------------------|------------------------------------------------------------|
| `orderController`  | `order_controller.go`   | Adaptador HTTP (Gin): converte requisições REST em chamadas ao `OrderService` |
| Consumer           | `cmd/consumer/main.go`  | Adaptador driven por eventos: consome mensagens da fila `orders-status` (inbound via mensageria) |

**Adapters de saída (driven)** — como a aplicação acessa sistemas externos:

| Adapter           | Arquivo                  | Descrição                                                       |
|-------------------|--------------------------|-----------------------------------------------------------------|
| `orderRepository` | `order_repository.go`    | Implementa `OrderRepository` persistindo em MongoDB              |
| `rabbitmq.Client` | `pkg/infra/rabbitmq/`    | Adaptador de mensageria: publica eventos (ex.: atualização de status) |
| `database.MongoDB`| `pkg/infra/database/`    | Cliente MongoDB usado pelo repositório                          |

### Fluxo da requisição (orders)

```
HTTP (Gin) → orderController (adapter inbound)
                  → OrderService (port/use case)
                        → OrderRepository (port)
                              → orderRepository + MongoDB (adapter outbound)
```

### Diagrama resumido

```
                    ┌─────────────────────────────────────┐
                    │           DOMÍNIO (Order)            │
                    └─────────────────────────────────────┘
                                        │
    ┌───────────────────┐               │               ┌───────────────────┐
    │  ADAPTERS INBOUND │               │               │ ADAPTERS OUTBOUND │
    │  (driving)        │               ▼               │  (driven)         │
    │                   │     ┌─────────────────┐       │                   │
    │ orderController   │────▶│  OrderService   │◀──────│ orderRepository   │
    │ (HTTP / Gin)      │     │  (port)         │       │ (MongoDB)         │
    │                   │     └────────┬────────┘       │                   │
    │ consumer          │              │                │ rabbitmq.Client   │
    │ (mensageria)      │              │                │ (publicação)      │
    └───────────────────┘              │                └───────────────────┘
                                       │
                                       ▼
                              ┌─────────────────┐
                              │ OrderRepository │
                              │ (port)          │
                              └─────────────────┘
```

## Diagrama de arquitetura

![Diagrama de arquitetura](img/arch.png)