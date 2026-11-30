package pixel_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	pixel "github.com/vidovo/pixel-go"
)

const key = "vdv_sk_0123456789abcdefghijklmnopqrstuvwxyz0123"

type received struct {
	method        string
	path          string
	authorization string
	contentType   string
	body          map[string]any
}

// collector is the collector, as far as these tests need it. The first part
// of the path says how to answer.
func collector(t *testing.T) (*httptest.Server, *received) {
	t.Helper()
	var got received
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got = received{r.Method, r.URL.Path, r.Header.Get("Authorization"), r.Header.Get("Content-Type"), nil}
		if err := json.Unmarshal(body, &got.body); err != nil {
			t.Errorf("the body is not JSON: %s", body)
		}
		switch {
		case strings.HasPrefix(r.URL.Path, "/wrong/"):
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"error": "event 0: order_id is missing"}`))
		case strings.HasPrefix(r.URL.Path, "/busy/"):
			w.Header().Set("Retry-After", "2")
			w.WriteHeader(http.StatusServiceUnavailable)
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	t.Cleanup(server.Close)
	return server, &got
}

// events is the JSON of events, as the collector reads it.
func events(t *testing.T, of string) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal([]byte(of), &body); err != nil {
		t.Fatal(err)
	}
	return body
}

func TestSendsAConversionWithTheSecretKey(t *testing.T) {
	server, got := collector(t)
	client := pixel.New(key, pixel.WithBaseURL(server.URL+"/ok/"))

	err := client.Send(context.Background(), pixel.Conversion{
		EventName:  "purchase",
		OrderID:    "5001",
		Value:      80.5,
		Currency:   "USD",
		Vidovo:     "1795000600000.1.7c9e6679",
		HappenedAt: time.Date(2026, 11, 30, 18, 20, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}

	want := received{
		method:        "POST",
		path:          "/ok/v1/server/events",
		authorization: "Bearer " + key,
		contentType:   "application/json",
		body: events(t, `{"events": [{
			"type": "conversion",
			"event_name": "purchase",
			"order_id": "5001",
			"value": 80.5,
			"currency": "USD",
			"vidovo": "1795000600000.1.7c9e6679",
			"happened_at": "2026-11-30T18:20:00Z"
		}]}`),
	}
	if !reflect.DeepEqual(*got, want) {
		t.Errorf("got %+v, want %+v", *got, want)
	}
}

func TestSendsSeveralEventsInOneRequest(t *testing.T) {
	server, got := collector(t)
	client := pixel.New(key, pixel.WithBaseURL(server.URL+"/ok"))

	err := client.Send(context.Background(),
		pixel.Conversion{EventName: "sign_up", EventID: "signup-7", CustomerID: "7"},
		&pixel.Refund{OrderID: "5001", RefundedTotal: 30, Currency: "USD"},
		&pixel.Cancellation{OrderID: "5002", EventName: "purchase"},
	)
	if err != nil {
		t.Fatal(err)
	}

	want := events(t, `{"events": [
		{"type": "conversion", "event_name": "sign_up", "event_id": "signup-7", "customer_id": "7"},
		{"type": "refund", "order_id": "5001", "refunded_total": 30, "currency": "USD"},
		{"type": "cancellation", "order_id": "5002", "event_name": "purchase"}
	]}`)
	if !reflect.DeepEqual(got.body, want) {
		t.Errorf("got %v, want %v", got.body, want)
	}
}

func TestSendsAValueOnlyWithItsCurrency(t *testing.T) {
	server, got := collector(t)
	client := pixel.New(key, pixel.WithBaseURL(server.URL+"/ok"))

	err := client.Send(context.Background(),
		pixel.Conversion{EventName: "sign_up", EventID: "a"},
		pixel.Conversion{EventName: "trial", EventID: "b", Value: 0, Currency: "USD"},
		pixel.Conversion{EventName: "purchase", EventID: "c", Value: 12.5},
	)
	if err != nil {
		t.Fatal(err)
	}

	want := events(t, `{"events": [
		{"type": "conversion", "event_name": "sign_up", "event_id": "a"},
		{"type": "conversion", "event_name": "trial", "event_id": "b", "value": 0, "currency": "USD"},
		{"type": "conversion", "event_name": "purchase", "event_id": "c", "value": 12.5}
	]}`)
	if !reflect.DeepEqual(got.body, want) {
		t.Errorf("got %v, want %v", got.body, want)
	}
}

func TestReturnsWhatVidovoSaysIsWrong(t *testing.T) {
	server, _ := collector(t)
	client := pixel.New(key, pixel.WithBaseURL(server.URL+"/wrong"))

	err := client.Send(context.Background(), pixel.Cancellation{})

	var answer *pixel.Error
	if !errors.As(err, &answer) {
		t.Fatalf("got %v, want a *pixel.Error", err)
	}
	want := pixel.Error{StatusCode: 400, Message: "event 0: order_id is missing"}
	if *answer != want {
		t.Errorf("got %+v, want %+v", *answer, want)
	}
	if err.Error() != "vidovo pixel: event 0: order_id is missing (400)" {
		t.Errorf("got %q", err.Error())
	}
}

func TestSaysHowLongToWaitWhenVidovoIsBusy(t *testing.T) {
	server, _ := collector(t)
	client := pixel.New(key, pixel.WithBaseURL(server.URL+"/busy"))

	err := client.Send(context.Background(), pixel.Cancellation{OrderID: "5002"})

	var answer *pixel.Error
	if !errors.As(err, &answer) {
		t.Fatalf("got %v, want a *pixel.Error", err)
	}
	want := pixel.Error{StatusCode: 503, Message: "Service Unavailable", RetryAfter: 2 * time.Second}
	if *answer != want {
		t.Errorf("got %+v, want %+v", *answer, want)
	}
}
