# Vidovo pixel for Go

Send conversions, refunds and cancellations from your server to the Vidovo pixel.

```bash
go get github.com/vidovo/pixel-go
```

Go 1.24 or newer. No dependencies.

## Usage

```go
client := pixel.New(os.Getenv("VIDOVO_PIXEL_SECRET_KEY"))

err := client.Send(ctx, pixel.Conversion{
	EventName: "purchase",
	OrderID:   "5001",
	Value:     80.00,
	Currency:  "USD",
	Vidovo:    order.Vidovo, // the text vidovo('checkout') gave your page
})

// RefundedTotal is everything refunded on the order so far
err = client.Send(ctx, pixel.Refund{OrderID: "5001", RefundedTotal: 30.00, Currency: "USD"})

err = client.Send(ctx, pixel.Cancellation{OrderID: "5001"})
```

The `Vidovo` field can be read on your server instead. The pixel keeps it in cookies on your site, so read it off a request the visitor's browser makes to your site, like your checkout, and save it with the order:

```go
order.Vidovo = pixel.VidovoFromRequest(r)
```

It is empty when the visitor is not tracked. A webhook or a background job has no cookies, so read it while the visitor is there.

`Send` takes several events, as values or pointers, and sends them in one request:

```go
err := client.Send(ctx,
	pixel.Conversion{EventName: "sign_up", EventID: "signup-7", CustomerID: "7", Vidovo: vidovo},
	pixel.Cancellation{OrderID: "5002"},
)
```

## Errors

An answer other than success is a `*pixel.Error`, with the message Vidovo sent.

```go
var answer *pixel.Error
if errors.As(err, &answer) && answer.RetryAfter > 0 {
	// 429 or 503: send it again after answer.RetryAfter
}
```

## Options

```go
pixel.New(secretKey,
	pixel.WithBaseURL("https://px.vidovo.com"),
	pixel.WithHTTPClient(&http.Client{Timeout: 5 * time.Second}),
)
```
