// Package pixel sends conversions, refunds and cancellations from your
// server to the Vidovo pixel.
//
//	client := pixel.New(os.Getenv("VIDOVO_PIXEL_SECRET_KEY"))
//
//	err := client.Send(ctx, pixel.Conversion{
//		EventName: "purchase",
//		OrderID:   "5001",
//		Value:     80.00,
//		Currency:  "USD",
//		Vidovo:    order.Vidovo,
//	})
package pixel

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// DefaultBaseURL is where the Vidovo pixel takes events from your server.
const DefaultBaseURL = "https://px.vidovo.com"

const eventsPath = "/v1/server/events"

// Client sends events with one pixel's secret key. It is safe to use from
// many goroutines.
type Client struct {
	secretKey  string
	url        string
	httpClient *http.Client
}

// Option changes how New makes a Client.
type Option func(*Client)

// WithBaseURL sends to another address than DefaultBaseURL.
func WithBaseURL(baseURL string) Option {
	return func(c *Client) { c.url = strings.TrimRight(baseURL, "/") + eventsPath }
}

// WithHTTPClient sends with httpClient. Without it, a Client gives up on a
// request after 10 seconds.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) { c.httpClient = httpClient }
}

// New makes a Client that sends with secretKey, the pixel's secret key that
// starts with vdv_sk_.
func New(secretKey string, options ...Option) *Client {
	c := &Client{
		secretKey:  secretKey,
		url:        DefaultBaseURL + eventsPath,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
	for _, option := range options {
		option(c)
	}
	return c
}

// Event is a Conversion, a Refund or a Cancellation, or a pointer to one.
type Event interface {
	event()
}

// Conversion is a sale, a sign-up, a booked call: any event your pixel
// lists. It needs an OrderID or an EventID.
type Conversion struct {
	// EventName is the event's name as your pixel lists it, like purchase or
	// booked_call.
	EventName string `json:"event_name"`
	// OrderID is your order number.
	OrderID string `json:"order_id,omitempty"`
	// EventID is your own ID for this event, the same one your page passes
	// to track.
	EventID string `json:"event_id,omitempty"`
	// Value is the amount before tax and shipping, like 80.00. It is sent
	// when Currency is set, so a value of 0 can be sent too.
	Value float64 `json:"value,omitempty"`
	// Currency is the three-letter currency code, like USD.
	Currency string `json:"currency,omitempty"`
	// CustomerID is your own ID for the customer's account. Never an email
	// address.
	CustomerID string `json:"customer_id,omitempty"`
	// DiscountCodes are the discount codes used, up to 10.
	DiscountCodes []string `json:"discount_codes,omitempty"`
	// Vidovo is the text vidovo('checkout') gave your page, unchanged.
	Vidovo string `json:"vidovo,omitempty"`
	// VisitorID is the visitor ID from vidovo('visitor', ...), in place of
	// Vidovo.
	VisitorID string `json:"visitor_id,omitempty"`
	// VisitID is the visit ID from vidovo('visitor', ...), sent with
	// VisitorID.
	VisitID string `json:"visit_id,omitempty"`
	// HappenedAt is when it happened, up to 7 days ago. Left zero, it is
	// when Vidovo receives it.
	HappenedAt time.Time `json:"happened_at,omitzero"`
}

// Refund is money that went back to the buyer of an order you reported.
type Refund struct {
	// OrderID is the order, written the way you sent it with the sale.
	OrderID string `json:"order_id"`
	// RefundedTotal is everything refunded on the order so far, like 30.00.
	// Not the amount of this one refund.
	RefundedTotal float64 `json:"refunded_total"`
	// Currency is the currency of RefundedTotal. Left empty, it is the
	// order's own.
	Currency string `json:"currency,omitempty"`
	// EventName is the event the order was sent as, like purchase. Left
	// empty, it is every event with this order ID.
	EventName string `json:"event_name,omitempty"`
}

// Cancellation is an order you reported that was cancelled.
type Cancellation struct {
	// OrderID is the order, written the way you sent it with the sale.
	OrderID string `json:"order_id"`
	// EventName is the event the order was sent as, like purchase. Left
	// empty, it is every event with this order ID.
	EventName string `json:"event_name,omitempty"`
}

func (Conversion) event()   {}
func (Refund) event()       {}
func (Cancellation) event() {}

// MarshalJSON writes the conversion with its type.
func (e Conversion) MarshalJSON() ([]byte, error) {
	type fields Conversion
	var value *float64
	if e.Value != 0 || e.Currency != "" {
		value = &e.Value
	}
	return json.Marshal(struct {
		Type string `json:"type"`
		fields
		Value *float64 `json:"value,omitempty"`
	}{"conversion", fields(e), value})
}

// MarshalJSON writes the refund with its type.
func (e Refund) MarshalJSON() ([]byte, error) {
	type fields Refund
	return json.Marshal(struct {
		Type string `json:"type"`
		fields
	}{"refund", fields(e)})
}

// MarshalJSON writes the cancellation with its type.
func (e Cancellation) MarshalJSON() ([]byte, error) {
	type fields Cancellation
	return json.Marshal(struct {
		Type string `json:"type"`
		fields
	}{"cancellation", fields(e)})
}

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

// Send sends events in one request. Vidovo takes all of them or none. An
// answer other than success is an *Error.
func (c *Client) Send(ctx context.Context, events ...Event) error {
	body, err := json.Marshal(struct {
		Events []Event `json:"events"`
	}{events})
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Authorization", "Bearer "+c.secretKey)
	request.Header.Set("Content-Type", "application/json")

	response, err := c.httpClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode/100 == 2 {
		return nil
	}

	var answer struct {
		Error string `json:"error"`
	}
	_ = json.NewDecoder(io.LimitReader(response.Body, 64<<10)).Decode(&answer)
	if answer.Error == "" {
		answer.Error = http.StatusText(response.StatusCode)
	}
	seconds, _ := strconv.Atoi(response.Header.Get("Retry-After"))
	return &Error{
		StatusCode: response.StatusCode,
		Message:    answer.Error,
		RetryAfter: time.Duration(seconds) * time.Second,
	}
}
