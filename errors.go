package gcs

import (
	"errors"
	"fmt"
	"net/http"
)

// GCSError represents an error response from the GCS Manager API.
type GCSError struct {
	// Code is the GCS API error code string (e.g. "not_found", "permission_denied").
	Code string
	// Message is the human-readable error message from the API.
	Message string
	// StatusCode is the HTTP status code.
	StatusCode int
	// RawBody is the raw response body, useful for debugging.
	RawBody []byte
}

func (e *GCSError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("gcs: %s: %s (HTTP %d)", e.Code, e.Message, e.StatusCode)
	}
	return fmt.Sprintf("gcs: %s (HTTP %d)", e.Message, e.StatusCode)
}

// IsNotFound reports whether err is a 404 Not Found GCS error.
func IsNotFound(err error) bool {
	var gcsErr *GCSError
	return errors.As(err, &gcsErr) && gcsErr.StatusCode == http.StatusNotFound
}

// IsForbidden reports whether err is a 403 Forbidden GCS error.
// This typically means the token lacks the required role or scope.
func IsForbidden(err error) bool {
	var gcsErr *GCSError
	return errors.As(err, &gcsErr) && gcsErr.StatusCode == http.StatusForbidden
}

// IsUnauthorized reports whether err is a 401 Unauthorized GCS error.
// This typically means the token is invalid or expired.
func IsUnauthorized(err error) bool {
	var gcsErr *GCSError
	return errors.As(err, &gcsErr) && gcsErr.StatusCode == http.StatusUnauthorized
}

// IsSubscriptionRequired reports whether err indicates a Globus subscription
// is required (403 with a subscription-related code).
func IsSubscriptionRequired(err error) bool {
	var gcsErr *GCSError
	return errors.As(err, &gcsErr) &&
		gcsErr.StatusCode == http.StatusForbidden &&
		gcsErr.Code == "subscription_required"
}

// IsConflict reports whether err is a 409 Conflict GCS error.
func IsConflict(err error) bool {
	var gcsErr *GCSError
	return errors.As(err, &gcsErr) && gcsErr.StatusCode == http.StatusConflict
}

// HTTPStatusCode returns the HTTP status code from a GCSError, or 0 if err
// is not a *GCSError.
func HTTPStatusCode(err error) int {
	var gcsErr *GCSError
	if errors.As(err, &gcsErr) {
		return gcsErr.StatusCode
	}
	return 0
}
