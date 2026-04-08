# Go Microservices (Order and Payment)

This project contains **two fully independent Go services**:

- `order-service`
- `payment-service`

Both services use:

- Go
- Gin (HTTP)
- PostgreSQL
- REST-only communication
- Manual dependency injection in `main.go`

## Architecture

```mermaid
flowchart LR
    Client --> Order Service
    Order Service --> order_db
    Order Service -->|POST /payments http.Client timeout = 2s| Payment Service
    Payment Service --> payment_db
```

## Failure handling

### Normal order flow
1. Client sends `POST /orders` to Order Service.
2. Order Service stores a new order with status `Pending`.
3. Order Service calls Payment Service `POST /payments` using a custom `http.Client` with a **2 second timeout**.
4. Payment Service stores the payment and returns:
   - `Authorized` if `amount <= 100000`
   - `Declined` if `amount > 100000`
5. Order Service updates the order status:
   - `Paid` when payment is authorized
   - `Failed` when payment is declined

### Payment Service unavailable
If the Payment Service is unavailable or the call times out:
- Order Service updates the order status to `Failed`
- Order Service returns **HTTP 503 Service Unavailable**

This makes the failure visible to clients and avoids silently leaving the order in an inconsistent state.

## Project structure

```text
microservices-clean-arch/
├── README.md
├── order-service/
│   ├── cmd/
│   ├── app/
│   ├── domain/
│   ├── internal/
│   ├── migrations/
│   ├── repository/
│   ├── transport/http/
│   ├── usecase/
│   └── go.mod
└── payment-service/
    ├── cmd/
    ├── app/
    ├── domain/
    ├── internal/
    ├── migrations/
    ├── repository/
    ├── transport/http/
    ├── usecase/
    └── go.mod
```

## Notes

- Money uses `int64` everywhere.
- REST is used for service-to-service communication.
- Repository interfaces are consumed from the use case layer.
- Dependency injection is wired manually in each `main.go`.
