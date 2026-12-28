# sellium-go

**sellium-go** is the official, production-ready Go (Golang) SDK for the Sellium API.  
It provides fully typed access to all Sellium endpoints, including stores, products, orders, coupons, customers, tickets, feedback, groups, blacklist management, and hosted checkouts.

The SDK is designed to be clean, safe, and easy to use, with a single client instance and logically grouped services.

---

## Features

- Covers **every Sellium API v1 endpoint**
- Strongly typed request and response models
- Clean service-based API (`Products`, `Orders`, `Coupons`, etc.)
- Built-in authentication via API key and Store ID
- Automatic error handling with typed API errors
- Pagination support on all list endpoints
- Rate limit metadata access
- Webhook signature verification
- No external dependencies

---

## Requirements

- Go 1.22 or newer

---

## Installation

```bash
go get github.com/Sellium-site/sellium-go
```

---

## Quick Start

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/Sellium-site/sellium-go"
)

func main() {
	client := sellium.NewClient(
		"YOUR_API_KEY",
		"YOUR_STORE_ID",
	)

	ctx := context.Background()

	products, _, err := client.Products.List(ctx, &sellium.ListProductsParams{
		Page:  1,
		Limit: 20,
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Products:", len(products.Data.Products))
}
```

---

## Authentication

All requests are authenticated using:

- `X-API-Key`
- `X-Store-ID`

These are automatically added by the client when you create it using `NewClient`.

---

## Client Configuration

```go
client := sellium.NewClient(
	"API_KEY",
	"STORE_ID",
	sellium.WithBaseURL("https://sellium.site/api/v1"), // the default
	sellium.WithUserAgent("my-app/1.0"),
)
```

Available options:

- `WithBaseURL(string)`
- `WithUserAgent(string)`
- `WithHTTPClient(*http.Client)`

---

## Services Overview

The SDK exposes one service per API group:

- `client.Store`
- `client.Products`
- `client.Orders`
- `client.Coupons`
- `client.Customers`
- `client.Feedback`
- `client.Tickets`
- `client.Blacklist`
- `client.Groups`
- `client.Checkout`

Each service contains methods that map directly to the Sellium API endpoints.

---

## Examples

### List Products

```go
products, meta, err := client.Products.List(ctx, &sellium.ListProductsParams{
	Page:  1,
	Limit: 10,
})
```

### Create a Product

```go
product, _, err := client.Products.Create(ctx, sellium.CreateProductRequest{
	Name:         "Example Product",
	PriceInCents: 999,
	DeliveryType: "file",
})
```

### Create an Order

```go
order, _, err := client.Orders.Create(ctx, sellium.CreateOrderRequest{
	ProductID:     "product_id",
	CustomerEmail: "customer@example.com",
	Quantity:      1,
})
```

The customer pays at `https://checkout.sellium.site/checkout/{order ID}`. Orders cannot be
deleted through the API: update the status to `canceled` instead.

### Clear a Value

A nil field is left alone. To set one to null, name it in `NullFields`:

```go
// Unlimited stock
_, _, err := client.Products.Update(ctx, "product_id", sellium.UpdateProductRequest{
	NullFields: []string{"stock_quantity"},
})
```

### Create a Checkout

Charge for something that is not a product in your store. `Price` is in major units
(`9.99`), not cents, and `Currency` must match the store's currency.

```go
checkout, _, err := client.Checkout.Create(ctx, sellium.CreateCheckoutRequest{
	ProductName:   "VIP access",
	Price:         9.99,
	Currency:      "USD",
	PaymentMethod: "stripe",
})
fmt.Println(checkout.Data.CheckoutURL)
```

### Top Up Store Credit

```go
topup, _, err := client.Customers.TopupBalance(ctx, "customer@example.com", sellium.TopupBalanceRequest{
	Amount: 25, // major units, not cents
})
```

### Reply to a Ticket

```go
_, _, err := client.Tickets.Reply(ctx, "ticket_id", sellium.ReplyTicketRequest{
	Message: "Thanks for contacting support!",
})
```

---

## Pagination

All list endpoints return pagination data:

```go
pagination := response.Data.Pagination
fmt.Println(pagination.Page, pagination.TotalPages, pagination.HasMore)
```

---

## Error Handling

API errors are returned as `*sellium.APIError`:

```go
if err != nil {
	if apiErr, ok := err.(*sellium.APIError); ok {
		fmt.Println(apiErr.Status, apiErr.Code, apiErr.Message, apiErr.Details)
	}
}
```

`Code` is `UNAUTHORIZED`, `FORBIDDEN` or `INSUFFICIENT_STOCK` where the API names the problem,
otherwise the status as a string (`"404"`). `Details` holds extra fields such as `missing_fields`.
On a `429`, `RetryAfter` is how many seconds to wait. The SDK does not retry by itself.

---

## Webhooks

Verify the signature against the **raw** request body, before parsing it:

```go
func handler(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	if !sellium.VerifyWebhookSignature(body, r.Header.Get(sellium.WebhookSignatureHeader), secret) {
		http.Error(w, "bad signature", http.StatusUnauthorized)
		return
	}
	var event sellium.WebhookPayload
	_ = json.Unmarshal(body, &event)
	if event.Event == "order.completed" {
		// event.Data
	}
}
```

The same function verifies dynamic delivery calls: pass their `X-Sellium-Signature` header.

---

## Rate Limiting

An API key may make 10,000 requests a minute and 100,000 an hour. What is left is on
`ResponseMeta` (`ResetSec` is a Unix timestamp):

```go
_, meta, _ := client.Products.List(ctx, &sellium.ListProductsParams{})
if meta != nil && meta.RateLimit != nil {
	fmt.Println("Remaining:", meta.RateLimit.Remaining)
}
```

---

## Build & Verify

From the repository root:

```bash
gofmt -w .
go test ./...
```

---

## Project Structure

```text
sellium-go/
├── core/        # Low-level HTTP client, models, errors
├── services/    # API endpoint groups
├── examples/    # Usage examples
└── sellium.go   # Public SDK entry point
```

---

## License

MIT License

---

## Contributing

Pull requests are welcome.  
Please ensure all code is formatted with `gofmt` and passes `go test ./...` before submitting.

---

## Support

For questions or issues related to the Sellium API, please refer to the official Sellium documentation or open an issue in this repository.
