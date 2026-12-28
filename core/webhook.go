package core

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strings"
)

// Header names Sellium signs with.
const (
	WebhookSignatureHeader = "X-Webhook-Signature"
	WebhookEventHeader     = "X-Webhook-Event"
	WebhookTimestampHeader = "X-Webhook-Timestamp"
	// DynamicDeliverySignatureHeader is sent on dynamic delivery calls, and only
	// when the product has a webhook secret.
	DynamicDeliverySignatureHeader = "X-Sellium-Signature"
)

// WebhookPayload is the JSON body of a store event webhook. The shape of Data
// depends on Event.
type WebhookPayload struct {
	Event     string          `json:"event"`
	Data      json.RawMessage `json:"data"`
	Timestamp string          `json:"timestamp"`
	StoreID   string          `json:"store_id"`
}

// VerifyWebhookSignature checks a webhook signature: HMAC-SHA256 over the raw
// request body, hex encoded.
//
// It works for store event webhooks (X-Webhook-Signature, bare hex) and dynamic
// delivery calls (X-Sellium-Signature, "sha256=<hex>"). Pass the body exactly as
// received: parsing and re-serialising the JSON changes the bytes. The
// comparison is constant time. A missing signature or empty secret is false.
func VerifyWebhookSignature(rawBody []byte, signature, secret string) bool {
	if signature == "" || secret == "" {
		return false
	}
	s := strings.ToLower(strings.TrimSpace(signature))
	received, err := hex.DecodeString(strings.TrimPrefix(s, "sha256="))
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(rawBody)
	return hmac.Equal(mac.Sum(nil), received)
}
