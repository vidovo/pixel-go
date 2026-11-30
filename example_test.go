package pixel_test

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/vidovo/pixel-go"
)

func ExampleClient_Send() {
	client := pixel.New(os.Getenv("VIDOVO_PIXEL_SECRET_KEY"))

	err := client.Send(context.Background(), pixel.Conversion{
		EventName: "purchase",
		OrderID:   "5001",
		Value:     80.00,
		Currency:  "USD",
		Vidovo:    "the text you saved with the order",
	})

	var answer *pixel.Error
	if errors.As(err, &answer) && answer.RetryAfter > 0 {
		// 429 or 503: send the same request again after answer.RetryAfter.
	}
}

func ExampleClient_Send_refundAndCancellation() {
	client := pixel.New(os.Getenv("VIDOVO_PIXEL_SECRET_KEY"))

	err := client.Send(context.Background(),
		// Everything refunded on the order so far.
		pixel.Refund{OrderID: "5001", RefundedTotal: 30.00, Currency: "USD"},
		pixel.Cancellation{OrderID: "5002"},
	)
	if err != nil {
		log.Print(err)
	}
}

func ExampleVidovoFromRequest() {
	http.HandleFunc("POST /checkout", func(w http.ResponseWriter, r *http.Request) {
		// The visitor's browser sends the pixel's cookies with the request.
		// Save what it reads with the order, and send it with the sale.
		vidovo := pixel.VidovoFromRequest(r)
		_ = vidovo
	})
}

func ExampleNew() {
	client := pixel.New(os.Getenv("VIDOVO_PIXEL_SECRET_KEY"),
		pixel.WithHTTPClient(&http.Client{Timeout: 5 * time.Second}),
	)
	_ = client
}
