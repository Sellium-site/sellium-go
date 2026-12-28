package services

import (
	"context"

	"github.com/Sellium-site/sellium-go/core"
)

type CheckoutService struct{ c *core.Client }

func NewCheckout(c *core.Client) *CheckoutService { return &CheckoutService{c: c} }

type CreateCheckoutRequest struct {
	StoreID       string  `json:"store_id"` // defaults to the client's store ID
	ProductName   string  `json:"product_name"`
	Price         float64 `json:"price"`          // unit price in MAJOR units (9.99), not cents
	Currency      string  `json:"currency"`       // uppercase ISO code, must match the store's currency
	PaymentMethod string  `json:"payment_method"` // stripe|paypal|square|cash_app|crypto|oxapay

	Quantity      int            `json:"quantity,omitempty"` // defaults to 1
	CustomerEmail string         `json:"customer_email,omitempty"`
	CustomerName  string         `json:"customer_name,omitempty"`
	Description   string         `json:"description,omitempty"`
	ReturnURL     string         `json:"return_url,omitempty"` // Sellium POSTs here when paid, not a browser redirect
	CancelURL     string         `json:"cancel_url,omitempty"` // Sellium POSTs here on expiry or failure
	Metadata      map[string]any `json:"metadata,omitempty"`
}

type CreateCheckoutResponse struct {
	Success bool          `json:"success"`
	Data    core.Checkout `json:"data"`
}

// Create makes a pending order for a custom line item and returns the hosted
// checkout URL to send the customer to.
func (s *CheckoutService) Create(ctx context.Context, req CreateCheckoutRequest) (*CreateCheckoutResponse, *core.ResponseMeta, error) {
	if req.StoreID == "" {
		req.StoreID = s.c.StoreID
	}
	var out CreateCheckoutResponse
	meta, err := s.c.Do(ctx, "POST", "/checkout", nil, req, &out)
	return &out, meta, err
}
