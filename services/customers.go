package services

import (
	"context"
	"net/url"
	"strconv"

	"github.com/Sellium-site/sellium-go/core"
)

type CustomersService struct{ c *core.Client }

func NewCustomers(c *core.Client) *CustomersService { return &CustomersService{c: c} }

type ListCustomersParams struct {
	Page  int
	Limit int
	Email string
}

type ListCustomersResponse struct {
	Success bool `json:"success"`
	Data    struct {
		Customers  []core.CustomerRow `json:"customers"`
		Pagination core.Pagination    `json:"pagination"`
	} `json:"data"`
}

func (s *CustomersService) List(ctx context.Context, p *ListCustomersParams) (*ListCustomersResponse, *core.ResponseMeta, error) {
	q := url.Values{}
	if p != nil {
		if p.Page > 0 {
			q.Set("page", strconv.Itoa(p.Page))
		}
		if p.Limit > 0 {
			q.Set("limit", strconv.Itoa(p.Limit))
		}
		if p.Email != "" {
			q.Set("email", p.Email)
		}
	}

	var out ListCustomersResponse
	meta, err := s.c.Do(ctx, "GET", "/customers", q, nil, &out)
	return &out, meta, err
}

type GetCustomerResponse struct {
	Success bool `json:"success"`
	Data    struct {
		Customer     core.CustomerDetail        `json:"customer"`
		RecentOrders []core.CustomerRecentOrder `json:"recent_orders"`
	} `json:"data"`
}

func (s *CustomersService) Get(ctx context.Context, email string) (*GetCustomerResponse, *core.ResponseMeta, error) {
	encoded := url.PathEscape(email)
	var out GetCustomerResponse
	meta, err := s.c.Do(ctx, "GET", "/customers/"+encoded, nil, nil, &out)
	return &out, meta, err
}

type TopupBalanceRequest struct {
	Amount float64 `json:"amount"` // MAJOR currency units (10.00), not cents. From 5 to 1,000,000

	CustomerName string         `json:"customer_name,omitempty"`
	ReturnURL    string         `json:"return_url,omitempty"` // Sellium POSTs here when paid, not a browser redirect
	CancelURL    string         `json:"cancel_url,omitempty"` // Sellium POSTs here on expiry or failure
	Metadata     map[string]any `json:"metadata,omitempty"`
}

type TopupBalanceResponse struct {
	Success bool              `json:"success"`
	Data    core.BalanceTopup `json:"data"`
}

// TopupBalance starts a store credit top-up that the customer pays on the hosted
// checkout. The store must have Store Balance switched on.
func (s *CustomersService) TopupBalance(ctx context.Context, email string, req TopupBalanceRequest) (*TopupBalanceResponse, *core.ResponseMeta, error) {
	var out TopupBalanceResponse
	meta, err := s.c.Do(ctx, "POST", "/customers/"+url.PathEscape(email)+"/balance/topup", nil, req, &out)
	return &out, meta, err
}
