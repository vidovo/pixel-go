package pixel

import (
	"fmt"
	"time"
)

// Error is an answer from Vidovo other than success.
type Error struct {
	// StatusCode is the HTTP status Vidovo answered with.
	StatusCode int
	// Message is what Vidovo said is wrong.
	Message string
	// RetryAfter is, on a 429 or a 503, how long to wait before sending the
	// same request again.
	RetryAfter time.Duration
}

func (e *Error) Error() string {
	return fmt.Sprintf("vidovo pixel: %s (%d)", e.Message, e.StatusCode)
}
