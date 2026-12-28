package core

import (
	"net/http"
	"strings"
	"time"
)

// Version of this SDK, sent in the default User-Agent.
const Version = "0.2.0"

// DefaultBaseURL is the production API.
const DefaultBaseURL = "https://sellium.site/api/v1"

type Client struct {
	BaseURL   string
	APIKey    string
	StoreID   string
	UserAgent string
	HTTP      *http.Client
}

type Option func(*Client)

func WithBaseURL(v string) Option { return func(c *Client) { c.BaseURL = v } }
func WithHTTPClient(h *http.Client) Option {
	return func(c *Client) { c.HTTP = h }
}
func WithUserAgent(v string) Option { return func(c *Client) { c.UserAgent = v } }

func New(apiKey, storeID string, opts ...Option) *Client {
	c := &Client{
		BaseURL:   DefaultBaseURL,
		APIKey:    apiKey,
		StoreID:   storeID,
		UserAgent: "sellium-go/" + Version,
		HTTP:      &http.Client{Timeout: 30 * time.Second},
	}
	for _, opt := range opts {
		opt(c)
	}
	c.BaseURL = strings.TrimRight(c.BaseURL, "/")
	return c
}
