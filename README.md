# Currencycloud Go Client

A production-grade Go SDK for the Currencycloud v2 API.

This client provides strongly typed domain models, repository-style service adapters, configurable HTTP transport, automatic authentication handling, retry support, webhook verification helpers, and support for acting on behalf of sub-accounts.

---

# Features

- Full Currencycloud v2 API client architecture
- Domain-driven package structure
- Lazy authentication and session management
- Automatic retry handling with exponential backoff
- Typed request/response models
- Repository-based service interfaces for testing and mocking
- Configurable environments and transport settings
- Sub-account scoping with `OnBehalfOf`
- Webhook verification utilities
- Goroutine-safe client usage
- Clean separation between domain and infrastructure layers

---

# Installation

```bash
go get github.com/iamkanishka/currencycloud-client-go
```

---

# Quick Start

```go
package main

import (
    "context"
    "fmt"
    "log"

    currencycloud "github.com/iamkanishka/currencycloud-client-go"
)

func main() {
    ctx := context.Background()

    client, err := currencycloud.NewClient(
        "user@example.com",
        "api-key",
        currencycloud.WithEnvironment(currencycloud.Demo),
    )
    if err != nil {
        log.Fatal(err)
    }

    defer client.Logout(ctx)

    balances, err := client.Balances.Find(ctx, currencycloud.FindBalancesParams{})
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println(balances)
}
```

---

# Client Initialization

## Standard Client

```go
client, err := currencycloud.NewClient(
    "user@example.com",
    "api-key",
)
```

## Panic-on-error Client

```go
client := currencycloud.MustNewClient(
    "user@example.com",
    "api-key",
)
```

---

# Environment Configuration

## Demo Environment

```go
client, err := currencycloud.NewClient(
    "user@example.com",
    "api-key",
    currencycloud.WithEnvironment(currencycloud.Demo),
)
```

## Production Environment

```go
client, err := currencycloud.NewClient(
    "user@example.com",
    "api-key",
    currencycloud.WithEnvironment(currencycloud.Production),
)
```

---

# Configuration Options

The SDK supports several runtime configuration options.

```go
client, err := currencycloud.NewClient(
    "user@example.com",
    "api-key",
    currencycloud.WithTimeout(60*time.Second),
    currencycloud.WithConnectTimeout(10*time.Second),
    currencycloud.WithMaxRetries(5),
    currencycloud.WithRetryBaseDelay(500*time.Millisecond),
    currencycloud.WithRetryMaxDelay(30*time.Second),
    currencycloud.WithUserAgent("my-app/1.0"),
)
```

Available options:

| Option                   | Description                        |
| ------------------------ | ---------------------------------- |
| `WithEnvironment`        | Set demo or production environment |
| `WithTimeout`            | Request timeout                    |
| `WithConnectTimeout`     | TCP connection timeout             |
| `WithMaxRetries`         | Maximum retry attempts             |
| `WithRetryBaseDelay`     | Base retry delay                   |
| `WithRetryMaxDelay`      | Maximum retry delay                |
| `WithTokenRefreshBuffer` | Token refresh window               |
| `WithUserAgent`          | Custom user-agent                  |
| `WithMaxIdleConns`       | HTTP idle connection pool size     |
| `WithBaseURL`            | Override API base URL              |

---

# Service APIs

The client exposes service repositories directly.

```go
client.Accounts
client.Balances
client.Beneficiaries
client.Contacts
client.Conversions
client.Funding
client.Payments
client.Payers
client.Rates
client.Reference
client.Reporting
client.Transactions
client.Transfers
client.Withdrawals
```

---

# Accounts

## Create Account

```go
account, err := client.Accounts.Create(ctx, currencycloud.CreateAccountParams{
    AccountName: "Example Ltd",
    LegalEntityType: "company",
})
```

## Find Accounts

```go
accounts, err := client.Accounts.Find(ctx, currencycloud.FindAccountsParams{})
```

---

# Balances

## Retrieve Balance

```go
balance, err := client.Balances.Get(ctx, "EUR")
```

## Find Balances

```go
balances, err := client.Balances.Find(ctx, currencycloud.FindBalancesParams{})
```

---

# Beneficiaries

## Create Beneficiary

```go
beneficiary, err := client.Beneficiaries.Create(ctx, currencycloud.CreateBeneficiaryParams{
    Name: "Vendor Ltd",
    Currency: "EUR",
    BankCountry: "DE",
})
```

## Verify Beneficiary

```go
verified, err := client.Beneficiaries.Verify(ctx, beneficiary.ID)
```

---

# Conversions

## Create Conversion

```go
conversion, err := client.Conversions.Create(ctx, currencycloud.CreateConversionParams{
    BuyCurrency: "EUR",
    SellCurrency: "USD",
    FixedSide: "buy",
    Amount: "1000",
})
```

## Find Conversions

```go
conversions, err := client.Conversions.Find(ctx, currencycloud.FindConversionsParams{})
```

---

# Payments

## Create Payment

```go
payment, err := client.Payments.Create(ctx, currencycloud.CreatePaymentParams{
    Currency: "EUR",
    Amount: "1000",
    Reason: "Invoice Payment",
})
```

## Find Payments

```go
payments, err := client.Payments.Find(ctx, currencycloud.FindPaymentsParams{})
```

---

# Transfers

## Create Transfer

```go
transfer, err := client.Transfers.Create(ctx, currencycloud.CreateTransferParams{
    Currency: "USD",
    Amount: "2500",
})
```

---

# Rates

## Basic Rate

```go
rate, err := client.Rates.GetBasic(ctx, currencycloud.BasicRateParams{
    BuyCurrency: "EUR",
    SellCurrency: "USD",
})
```

## Detailed Rate

```go
rate, err := client.Rates.GetDetailed(ctx, currencycloud.DetailedRateParams{
    BuyCurrency: "EUR",
    SellCurrency: "USD",
})
```

---

# Sub-Account Access

Use `OnBehalfOf` to scope requests to a sub-account contact.

```go
subClient := client.OnBehalfOf("contact-uuid")

conversion, err := subClient.Conversions.Create(
    ctx,
    currencycloud.CreateConversionParams{
        BuyCurrency: "EUR",
        SellCurrency: "USD",
        Amount: "5000",
    },
)
```

---

# Webhook Verification

```go
payload := []byte(rawBody)

err := currencycloud.VerifyWebhook(
    payload,
    signature,
    secret,
    timestamp,
)

if err != nil {
    log.Fatal(err)
}
```

Available helpers:

```go
currencycloud.VerifyWebhook
currencycloud.ComputeWebhookSignature
currencycloud.ParseWebhookPayload
```

---

# Error Handling

The SDK exposes typed API errors.

```go
if err != nil {
    switch e := err.(type) {
    case *currencycloud.AuthenticationError:
        log.Println("authentication failed", e)

    case *currencycloud.BadRequestError:
        log.Println("bad request", e)

    case *currencycloud.NotFoundError:
        log.Println("resource not found", e)

    default:
        log.Println("unexpected error", err)
    }
}
```

Available error types:

- `AuthenticationError`
- `ForbiddenError`
- `BadRequestError`
- `NotFoundError`
- `TooManyRequestsError`
- `InternalServerError`
- `NetworkError`
- `UnexpectedError`

---

# Retry Handling

Retryable requests automatically use exponential backoff.

Retry behavior is configurable through:

```go
currencycloud.WithMaxRetries(...)
currencycloud.WithRetryBaseDelay(...)
currencycloud.WithRetryMaxDelay(...)
```

Use:

```go
currencycloud.IsRetryable(err)
```

to determine whether an error should be retried.

---

# Testing

All service groups expose interfaces instead of concrete implementations.

This allows clean dependency injection and mocking.

```go
type BalanceService interface {
    Get(ctx context.Context, currency string) (*balance.Entity, error)
}
```

Example:

```go
func TestSomething(t *testing.T) {
    mockBalances := &MockBalanceRepository{}

    app := NewApplication(mockBalances)

    // test logic
}
```

---

# Architecture

The SDK follows a layered DDD-inspired architecture.

## Domain Layer

Contains:

- Entities
- Value objects
- Repository interfaces
- Shared domain errors

## Infrastructure Layer

Contains:

- HTTP transport
- Authentication/session handling
- API adapters
- Runtime configuration

## Public Package

The root package acts as a clean facade over the internal structure.

---

# Thread Safety

`Client` is safe for concurrent use across goroutines.

Recommended usage:

- Create one shared client
- Reuse it across requests
- Logout once during shutdown

---

# Notes

- Authentication is lazy and automatically triggered on the first request.
- Sessions are internally reused.
- HTTP connections are pooled.
- Retry handling is centralized.
- API models are strongly typed.

---

# TODO

Potential future additions:

- Streaming webhook listener
- Rate limit telemetry
- OpenTelemetry integration
- Circuit breaker middleware
- Request tracing hooks
- Sandbox fixtures

---

# License

MIT License
