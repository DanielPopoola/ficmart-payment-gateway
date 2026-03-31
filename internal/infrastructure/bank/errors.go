package bank

import (
	"errors"
	"fmt"
)

// BankError is a structured representation of a failed bank API response.
type BankError struct {
	Code       string
	Message    string
	StatusCode int
}

// BankErrorResponse models the bank's JSON error schema.
type BankErrorResponse struct {
	Err     string `json:"error"`
	Message string `json:"message"`
}

// Error returns the formatted error string.
func (e *BankError) Error() string {
	return fmt.Sprintf("bank error [%s]: %s (status: %d)", e.Code, e.Message, e.StatusCode)
}

// IsRetryable reports whether this bank error is transient and worth retrying.
func (e *BankError) IsRetryable() bool {
	return e.StatusCode >= 500
}

// IsBankError unwraps err into BankError when possible.
func IsBankError(err error) (*BankError, bool) {
	var bankErr *BankError
	ok := errors.As(err, &bankErr)
	return bankErr, ok
}
