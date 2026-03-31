package bank

import "time"

// AuthorizationRequest is the payload for creating an authorization in the bank API.
type AuthorizationRequest struct {
	Amount      int64  `json:"amount"`
	CardNumber  string `json:"card_number"`
	Cvv         string `json:"cvv"`
	ExpiryMonth int    `json:"expiry_month"`
	ExpiryYear  int    `json:"expiry_year"`
}

// AuthorizationResponse is the successful authorization response from the bank API.
type AuthorizationResponse struct {
	Amount          int64     `json:"amount"`
	Currency        string    `json:"currency"`
	Status          string    `json:"status"`
	AuthorizationID string    `json:"authorization_id"`
	CreatedAt       time.Time `json:"created_at"`
	ExpiresAt       time.Time `json:"expires_at"`
}

// CaptureRequest is the payload for capturing an authorization.
type CaptureRequest struct {
	Amount          int64  `json:"amount"`
	AuthorizationID string `json:"authorization_id"`
}

// CaptureResponse is the successful response for capture requests.
type CaptureResponse struct {
	Amount          int64     `json:"amount"`
	Currency        string    `json:"currency"`
	AuthorizationID string    `json:"authorization_id"`
	CaptureID       string    `json:"capture_id"`
	Status          string    `json:"status"`
	CapturedAt      time.Time `json:"captured_at"`
}

// VoidRequest is the payload for voiding an authorization.
type VoidRequest struct {
	AuthorizationID string `json:"authorization_id"`
}

// VoidResponse is the successful response for void requests.
type VoidResponse struct {
	AuthorizationID string    `json:"authorization_id"`
	Status          string    `json:"status"`
	VoidID          string    `json:"void_id"`
	VoidedAt        time.Time `json:"voided_at"`
}

// RefundRequest is the payload for refunding a captured payment.
type RefundRequest struct {
	Amount    int64  `json:"amount"`
	CaptureID string `json:"capture_id"`
}

// RefundResponse is the successful response for refund requests.
type RefundResponse struct {
	Amount     int64     `json:"amount"`
	Currency   string    `json:"currency"`
	Status     string    `json:"status"`
	CaptureID  string    `json:"capture_id"`
	RefundID   string    `json:"refund_id"`
	RefundedAt time.Time `json:"refunded_at"`
}
