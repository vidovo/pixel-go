package pixel

import (
	"bytes"
	"context"
	"encoding/json"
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
