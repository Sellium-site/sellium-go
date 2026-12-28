package core

import "fmt"

type APIErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// APIError is any non-success response. Code is UNAUTHORIZED, FORBIDDEN or
// INSUFFICIENT_STOCK where the API names the problem, otherwise the HTTP status
// as a string ("400", "404", "429").
type APIError struct {
	Status  int
	Code    string
	Message string
	Raw     []byte

	// Details holds the extra fields the API sent with the error, for example
	// missing_fields, valid_values or available_stock.
	Details map[string]any
	// RetryAfter is how many seconds to wait before trying again. Set on a 429.
	RetryAfter int
}

func (e *APIError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("sellium API error (%d) %s: %s", e.Status, e.Code, e.Message)
	}
	return fmt.Sprintf("sellium API error (%d): %s", e.Status, e.Message)
}
