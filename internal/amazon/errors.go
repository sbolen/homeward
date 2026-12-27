package amazon

import (
	"errors"
	"fmt"
	"strings"
)

// AuthError means Amazon rejected the stored session (HTTP 401).
type AuthError struct {
	Message string
}

func (e *AuthError) Error() string {
	if e.Message == "" {
		return "Amazon rejected this session. Reconnect with fresh cookies to continue."
	}
	return e.Message
}

// HTTPError reports a non-success response from Amazon.
type HTTPError struct {
	Status int
	Body   string
	URL    string
}

func (e *HTTPError) Error() string {
	body := strings.TrimSpace(e.Body)
	if len(body) > 240 {
		body = body[:240] + "…"
	}
	if body == "" {
		return fmt.Sprintf("Amazon returned HTTP %d", e.Status)
	}
	return fmt.Sprintf("Amazon returned HTTP %d: %s", e.Status, body)
}

// IsAuthError reports whether err represents an expired or rejected session.
func IsAuthError(err error) bool {
	if err == nil {
		return false
	}
	var ae *AuthError
	if errors.As(err, &ae) {
		return true
	}
	var he *HTTPError
	if errors.As(err, &he) {
		return he.Status == 401
	}
	return false
}

// IsRetryableStatus reports whether an HTTP status is worth retrying.
func IsRetryableStatus(status int) bool {
	return status == 408 || status == 425 || status == 429 || status >= 500
}
