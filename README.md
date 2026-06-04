# byaparmate/billing

A thread-safe, zero-dependency (outside stdlib) REST billing API for Go. Built for open-source, self-hosted billing — fine-grained control over customers, plans, subscriptions, invoices, payments, and refunds.

## Features

| Layer                          | Details                                                                   |
| ------------------------------ | ------------------------------------------------------------------------- |
| **Concurrency**                | `sync.RWMutex` on every store — safe for concurrent HTTP traffic          |
| **Zero external runtime deps** | Only `net/http` and `encoding/json`                                       |
| **Extensible**                 | Add a new resource type = 1 model struct + 1 store file + handler methods |

## What's inside

```
billing/
├── billing.go              # public API facade (package billing)
├── openapi.yaml            # OpenAPI 3.0 spec
├── go.mod                  # module github.com/itsmelaxman/go-billing
├── README.md
├── LICENSE
├── cmd/
│   └── server/
│       └── main.go         # HTTP entry point
└── internal/
    ├── api/
    │   └── handlers.go     # HTTP handlers & route registration
    ├── models/
    │   └── models.go       # domain model definitions
    └── store/
        ├── customer.go
        ├── plan.go
        ├── subscription.go
        ├── invoice.go
        ├── payment.go
        └── refund.go
```

## Quick start

```bash
go mod tidy
go run ./cmd/server
```

Server is up at **`http://localhost:8080`**.

## Tests

```bash
go build ./...
```

## License

MIT — see [LICENSE](LICENSE)
