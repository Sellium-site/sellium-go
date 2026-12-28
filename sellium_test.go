package sellium_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"

	sellium "github.com/Sellium-site/sellium-go"
	"github.com/Sellium-site/sellium-go/services"
)

// The sample API responses are in testdata/fixtures.json.
type fixture struct {
	Status     int             `json:"status"`
	RetryAfter string          `json:"retry_after"`
	Body       json.RawMessage `json:"body"`
}

type mock struct {
	fixtures map[string]fixture
	next     string

	request string
	header  http.Header
	body    string
}

func (m *mock) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b, _ := io.ReadAll(r.Body)
	m.request = r.Method + " " + strings.TrimPrefix(r.RequestURI, "/api/v1")
	m.header, m.body = r.Header, string(b)

	f, ok := m.fixtures[m.next]
	if !ok {
		panic("no fixture " + m.next)
	}
	w.Header().Set("X-RateLimit-Limit", "10000")
	w.Header().Set("X-RateLimit-Remaining", "9999")
	w.Header().Set("X-RateLimit-Reset", "1798500000")
	if f.RetryAfter != "" {
		w.Header().Set("Retry-After", f.RetryAfter)
	}
	w.WriteHeader(f.Status)
	if string(f.Body) != "null" {
		_, _ = w.Write(f.Body)
	}
}

func setup(t *testing.T) (*mock, *sellium.Client) {
	t.Helper()
	raw, err := os.ReadFile("testdata/fixtures.json")
	if err != nil {
		t.Fatal(err)
	}
	m := &mock{}
	if err := json.Unmarshal(raw, &m.fixtures); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(m)
	t.Cleanup(srv.Close)
	return m, sellium.NewClient("k", "s", sellium.WithBaseURL(srv.URL+"/api/v1/"))
}

func ptr[T any](v T) *T { return &v }

// dropped lists the JSON paths in want whose value is missing from got. Nulls
// and zero values are ignored, because omitempty leaves them out.
func dropped(path string, want, got any, out *[]string) {
	switch w := want.(type) {
	case map[string]any:
		g, _ := got.(map[string]any)
		for k, v := range w {
			dropped(path+"."+k, v, g[k], out)
		}
	case []any:
		g, _ := got.([]any)
		for i, v := range w {
			if i < len(g) {
				dropped(path+"[]", v, g[i], out)
			} else {
				*out = append(*out, path+"[]")
			}
		}
	default:
		if want != nil && !reflect.ValueOf(want).IsZero() && !reflect.DeepEqual(want, got) {
			*out = append(*out, path)
		}
	}
}

func TestEveryMethod(t *testing.T) {
	m, c := setup(t)
	ctx := context.Background()
	type result struct {
		out  any
		meta *sellium.ResponseMeta
		err  error
	}
	cases := []struct {
		fixture, request, body string
		call                   func() result
	}{
		{"store.get", "GET /store", "", func() result { o, r, e := c.Store.Get(ctx); return result{o, r, e} }},
		{"products.list", "GET /products?active=false&page=2", "", func() result {
			o, r, e := c.Products.List(ctx, &sellium.ListProductsParams{Page: 2, Active: ptr(false)})
			return result{o, r, e}
		}},
		{"products.get", "GET /products/a%2Fb", "", func() result { o, r, e := c.Products.Get(ctx, "a/b"); return result{o, r, e} }},
		{"products.create", "POST /products", `{"name":"N","price_in_cents":5,"delivery_type":"service","variants":[{"id":"a","title":"A","price_in_cents":1}]}`, func() result {
			o, r, e := c.Products.Create(ctx, sellium.CreateProductRequest{Name: "N", PriceInCents: 5, DeliveryType: "service",
				Variants: []sellium.ProductVariant{{ID: "a", Title: "A", PriceInCents: 1}}})
			return result{o, r, e}
		}},
		{"products.update", "PATCH /products/x", `{"price_in_cents":7,"stock_quantity":null}`, func() result {
			o, r, e := c.Products.Update(ctx, "x", sellium.UpdateProductRequest{PriceInCents: ptr(7), NullFields: []string{"stock_quantity"}})
			return result{o, r, e}
		}},
		{"products.delete", "DELETE /products/x", "", func() result { o, r, e := c.Products.Delete(ctx, "x"); return result{o, r, e} }},
		{"orders.list", "GET /orders?status=completed", "", func() result {
			o, r, e := c.Orders.List(ctx, &sellium.ListOrdersParams{Status: "completed"})
			return result{o, r, e}
		}},
		{"orders.get", "GET /orders/x", "", func() result { o, r, e := c.Orders.Get(ctx, "x"); return result{o, r, e} }},
		{"orders.create", "POST /orders", `{"product_id":"p","customer_email":"e","quantity":2}`, func() result {
			o, r, e := c.Orders.Create(ctx, sellium.CreateOrderRequest{ProductID: "p", CustomerEmail: "e", Quantity: 2})
			return result{o, r, e}
		}},
		{"orders.complete", "PATCH /orders/x", `{"status":"completed"}`, func() result {
			o, r, e := c.Orders.Update(ctx, "x", services.UpdateOrderRequest{Status: ptr("completed")})
			return result{o, r, e}
		}},
		{"coupons.list", "GET /coupons?code=A", "", func() result {
			o, r, e := c.Coupons.List(ctx, &sellium.ListCouponsParams{Code: "A"})
			return result{o, r, e}
		}},
		{"coupons.get", "GET /coupons/x", "", func() result { o, r, e := c.Coupons.Get(ctx, "x"); return result{o, r, e} }},
		{"coupons.create", "POST /coupons", `{"code":"N","type":"percentage","value":7.5}`, func() result {
			o, r, e := c.Coupons.Create(ctx, sellium.CreateCouponRequest{Code: "N", Type: "percentage", Value: 7.5})
			return result{o, r, e}
		}},
		{"coupons.update", "PATCH /coupons/x", `{"expires_at":null,"is_active":false}`, func() result {
			o, r, e := c.Coupons.Update(ctx, "x", services.UpdateCouponRequest{IsActive: ptr(false), NullFields: []string{"expires_at"}})
			return result{o, r, e}
		}},
		{"coupons.delete", "DELETE /coupons/x", "", func() result { o, r, e := c.Coupons.Delete(ctx, "x"); return result{o, r, e} }},
		{"customers.list", "GET /customers?limit=5", "", func() result {
			o, r, e := c.Customers.List(ctx, &sellium.ListCustomersParams{Limit: 5})
			return result{o, r, e}
		}},
		{"customers.get", "GET /customers/a+b@example.com", "", func() result { o, r, e := c.Customers.Get(ctx, "a+b@example.com"); return result{o, r, e} }},
		{"customers.topup", "POST /customers/a+b@example.com/balance/topup", `{"amount":25}`, func() result {
			o, r, e := c.Customers.TopupBalance(ctx, "a+b@example.com", sellium.TopupBalanceRequest{Amount: 25})
			return result{o, r, e}
		}},
		{"checkout.create", "POST /checkout", `{"store_id":"s","product_name":"VIP","price":9.99,"currency":"USD","payment_method":"stripe"}`, func() result {
			o, r, e := c.Checkout.Create(ctx, sellium.CreateCheckoutRequest{ProductName: "VIP", Price: 9.99, Currency: "USD", PaymentMethod: "stripe"})
			return result{o, r, e}
		}},
		{"tickets.list", "GET /tickets?priority=low", "", func() result {
			o, r, e := c.Tickets.List(ctx, &sellium.ListTicketsParams{Priority: "low"})
			return result{o, r, e}
		}},
		{"tickets.get", "GET /tickets/x", "", func() result { o, r, e := c.Tickets.Get(ctx, "x"); return result{o, r, e} }},
		{"tickets.reply", "POST /tickets/x/reply", `{"message":"Hi"}`, func() result {
			o, r, e := c.Tickets.Reply(ctx, "x", sellium.ReplyTicketRequest{Message: "Hi"})
			return result{o, r, e}
		}},
		{"tickets.update", "PATCH /tickets/x", `{"status":"closed"}`, func() result {
			o, r, e := c.Tickets.Update(ctx, "x", services.UpdateTicketRequest{Status: ptr("closed")})
			return result{o, r, e}
		}},
		{"feedback.list", "GET /feedback?rating=5", "", func() result {
			o, r, e := c.Feedback.List(ctx, &services.ListFeedbackParams{Rating: ptr(5)})
			return result{o, r, e}
		}},
		{"feedback.get", "GET /feedback/x", "", func() result { o, r, e := c.Feedback.Get(ctx, "x"); return result{o, r, e} }},
		{"feedback.update", "PATCH /feedback/x", `{"response":""}`, func() result {
			o, r, e := c.Feedback.Update(ctx, "x", services.UpdateFeedbackRequest{Response: ptr("")})
			return result{o, r, e}
		}},
		{"groups.list", "GET /groups?search=a", "", func() result {
			o, r, e := c.Groups.List(ctx, &services.ListGroupsParams{Search: "a"})
			return result{o, r, e}
		}},
		{"groups.get", "GET /groups/x", "", func() result { o, r, e := c.Groups.Get(ctx, "x"); return result{o, r, e} }},
		{"groups.create", "POST /groups", `{"name":"G"}`, func() result {
			o, r, e := c.Groups.Create(ctx, services.CreateGroupRequest{Name: "G"})
			return result{o, r, e}
		}},
		{"groups.update", "PATCH /groups/x", `{"image_url":null,"name":"G2"}`, func() result {
			o, r, e := c.Groups.Update(ctx, "x", sellium.UpdateGroupRequest{Name: ptr("G2"), NullFields: []string{"image_url"}})
			return result{o, r, e}
		}},
		{"groups.delete", "DELETE /groups/x", "", func() result { o, r, e := c.Groups.Delete(ctx, "x"); return result{o, r, e} }},
		{"blacklist.list", "GET /blacklist?type=ip", "", func() result {
			o, r, e := c.Blacklist.List(ctx, &services.ListBlacklistParams{Type: "ip"})
			return result{o, r, e}
		}},
		{"blacklist.get", "GET /blacklist/x", "", func() result { o, r, e := c.Blacklist.Get(ctx, "x"); return result{o, r, e} }},
		{"blacklist.create", "POST /blacklist", `{"type":"ip","value":"1.1.1.1"}`, func() result {
			o, r, e := c.Blacklist.Create(ctx, services.CreateBlacklistEntryRequest{Type: "ip", Value: "1.1.1.1"})
			return result{o, r, e}
		}},
		{"blacklist.delete", "DELETE /blacklist/x", "", func() result { o, r, e := c.Blacklist.Delete(ctx, "x"); return result{o, r, e} }},
	}
	for _, tc := range cases {
		t.Run(tc.fixture, func(t *testing.T) {
			m.next = tc.fixture
			got := tc.call()
			if got.err != nil {
				t.Fatal(got.err)
			}
			if m.request != tc.request {
				t.Errorf("request = %q, want %q", m.request, tc.request)
			}
			if m.body != tc.body {
				t.Errorf("body = %s, want %s", m.body, tc.body)
			}
			if m.header.Get("X-API-Key") != "k" || m.header.Get("X-Store-ID") != "s" || m.header.Get("User-Agent") != "sellium-go/"+sellium.Version {
				t.Errorf("headers = %v", m.header)
			}
			if rl := got.meta.RateLimit; rl == nil || rl.Remaining != 9999 || rl.ResetSec != 1798500000 {
				t.Errorf("rate limit = %+v", rl)
			}

			// Every value the server sent must survive the typed structs.
			var want, have any
			b, _ := json.Marshal(got.out)
			_ = json.Unmarshal(b, &have)
			_ = json.Unmarshal(m.fixtures[tc.fixture].Body, &want)
			var lost []string
			dropped("", want, have, &lost)
			sort.Strings(lost)
			if len(lost) > 0 {
				t.Errorf("fields lost in decoding: %v", lost)
			}
		})
	}
}

func TestPaginationHasMore(t *testing.T) {
	m, c := setup(t)
	// Coupons do not send has_more: page 1 of 2 means there is more.
	m.next = "coupons.list"
	r, _, err := c.Coupons.List(context.Background(), nil)
	if err != nil || !r.Data.Pagination.HasMore || r.Data.Pagination.TotalPages != 2 {
		t.Errorf("pagination = %+v, err %v", r.Data.Pagination, err)
	}
	m.next = "groups.list"
	g, _, err := c.Groups.List(context.Background(), nil)
	if err != nil || g.Data.Pagination.HasMore {
		t.Errorf("pagination = %+v, err %v", g.Data.Pagination, err)
	}
}

func TestUnlimitedStock(t *testing.T) {
	for body, want := range map[string]sellium.Product{
		`{"id":"a","stock_quantity":null}`: {ID: "a", UnlimitedStock: true},
		`{"id":"a","stock_quantity":0}`:    {ID: "a"},
		`{"id":"a","stock_quantity":4}`:    {ID: "a", StockQuantity: 4},
		`{"id":"a"}`:                       {ID: "a"},
	} {
		var p sellium.Product
		if err := json.Unmarshal([]byte(body), &p); err != nil || !reflect.DeepEqual(p, want) {
			t.Errorf("%s: %+v, err %v", body, p, err)
		}
	}
}

func TestCouponHelper(t *testing.T) {
	m, c := setup(t)
	m.next = "coupons.create"
	r, _, err := c.Coupons.Create(context.Background(), sellium.CreateCouponRequest{})
	if err != nil {
		t.Fatal(err)
	}
	coupon, err := r.Coupon()
	if err != nil || coupon.Code != "NEW" || coupon.Value != 7.5 {
		t.Errorf("coupon = %+v, err %v", coupon, err)
	}
}

func TestErrors(t *testing.T) {
	m, c := setup(t)
	fail := func(name string) *sellium.APIError {
		t.Helper()
		m.next = name
		_, _, err := c.Store.Get(context.Background())
		var e *sellium.APIError
		if !errors.As(err, &e) {
			t.Fatalf("%s: err = %v, want *APIError", name, err)
		}
		return e
	}
	e := fail("error.missing_fields")
	if e.Status != 400 || e.Code != "400" || !strings.Contains(e.Message, "Missing required fields") ||
		!reflect.DeepEqual(e.Details, map[string]any{"missing_fields": []any{"price_in_cents", "delivery_type"}}) {
		t.Errorf("missing fields: %+v", e)
	}
	if e := fail("error.unauthorized"); e.Status != 401 || e.Code != "UNAUTHORIZED" {
		t.Errorf("unauthorized: %+v", e)
	}
	if e := fail("error.forbidden"); e.Status != 403 || e.Code != "FORBIDDEN" {
		t.Errorf("forbidden: %+v", e)
	}
	if e := fail("error.rate_limited"); e.Status != 429 || e.RetryAfter <= 0 {
		t.Errorf("rate limited: %+v", e)
	}
	// An error with an empty body is still an error.
	if e := fail("error.method_not_allowed"); e.Status != 405 {
		t.Errorf("method not allowed: %+v", e)
	}
}

func TestVerifyWebhookSignature(t *testing.T) {
	body, secret := []byte(`{"event":"order.completed","data":{"note":"café"}}`), "whsec_test"
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	sig := hex.EncodeToString(mac.Sum(nil))
	for _, s := range []string{sig, "sha256=" + sig, strings.ToUpper(sig)} {
		if !sellium.VerifyWebhookSignature(body, s, secret) {
			t.Errorf("%q rejected", s)
		}
	}
	for _, s := range []string{"", "sha256=", "zz", sig[2:], strings.Repeat("é", 64)} {
		if sellium.VerifyWebhookSignature(body, s, secret) {
			t.Errorf("%q accepted", s)
		}
	}
	if sellium.VerifyWebhookSignature(append(body, ' '), sig, secret) ||
		sellium.VerifyWebhookSignature(body, sig, "whsec_other") || sellium.VerifyWebhookSignature(body, sig, "") {
		t.Error("changed body, wrong secret or empty secret accepted")
	}
}

func TestDefaultBaseURL(t *testing.T) {
	if sellium.DefaultBaseURL != "https://sellium.site/api/v1" {
		t.Error(sellium.DefaultBaseURL)
	}
}
