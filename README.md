<p align="center">
  <img src="https://raw.githubusercontent.com/vidovo/pixel-go/main/docs/image.png" alt="Vidovo pixel for Go" width="100%">
</p>

<p align="center">
  <a href="https://pkg.go.dev/github.com/vidovo/pixel-go"><img src="https://pkg.go.dev/badge/github.com/vidovo/pixel-go.svg" alt="Go Reference"></a>
  <a href="https://github.com/vidovo/pixel-go/tags"><img src="https://img.shields.io/github/v/tag/vidovo/pixel-go?label=version&sort=semver&color=2e9a6b" alt="Version"></a>
  <a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/vidovo/pixel-go?color=00ADD8" alt="Go version"></a>
  <a href="https://github.com/vidovo/pixel-go/actions/workflows/ci.yml"><img src="https://github.com/vidovo/pixel-go/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/vidovo/pixel-go?color=55635f" alt="License"></a>
</p>

Send conversions, refunds and cancellations from your server to the Vidovo pixel. A sale your server sends is confirmed, and it still counts when the buyer's browser blocks the pixel or closes too soon.

## Install

```bash
go get github.com/vidovo/pixel-go
```

Go 1.24 or newer. No dependencies.

## Usage

```go
package shop

import (
	"context"
	"os"

	"github.com/vidovo/pixel-go"
)

var vidovo = pixel.New(os.Getenv("VIDOVO_PIXEL_SECRET_KEY"))

// OrderPaid runs when an order is paid. buyer is what pixel.VidovoFromRequest
// read at checkout, saved with the order.
func OrderPaid(ctx context.Context, orderID string, total float64, buyer string) error {
	return vidovo.Send(ctx, pixel.Conversion{
		EventName: "purchase",
		OrderID:   orderID,
		Value:     total,
		Currency:  "USD",
		Vidovo:    buyer,
	})
}
```

### Refunds and cancellations

`RefundedTotal` is everything refunded on the order so far.

```go
err := vidovo.Send(ctx, pixel.Refund{OrderID: "5001", RefundedTotal: 30.00, Currency: "USD"})

err = vidovo.Send(ctx, pixel.Cancellation{OrderID: "5002"})
```

`Send` takes several events, as values or pointers, and sends them in one request. Vidovo takes all of them or none.

### The buyer

A sale is credited to the Vidovo link that brought its buyer. The pixel keeps the buyer in cookies on your site, so read them off a request the buyer's browser makes, like your checkout, and save the result with the order:

```go
http.HandleFunc("POST /checkout", func(w http.ResponseWriter, r *http.Request) {
	order.Vidovo = pixel.VidovoFromRequest(r)
})
```

It is empty when the buyer is not tracked. A payment webhook or a background job has no cookies, so read it while the buyer is there.

If you get the pixel's cookie some other way, pass the `_vdv_visitor` value in `Vidovo` as it is, and the SDK turns it into what Vidovo reads:

```go
err := vidovo.Send(ctx, pixel.Conversion{EventName: "purchase", OrderID: "5001", Vidovo: order.VdvVisitorCookie})
```

`Vidovo` also takes the text `vidovo('checkout')` gives your page.

## Errors

An answer other than success is a `*pixel.Error`, with the message Vidovo sent.

```go
var answer *pixel.Error
if errors.As(err, &answer) && answer.RetryAfter > 0 {
	// 429 or 503: send the same request again after answer.RetryAfter
}
```

## Options

```go
vidovo := pixel.New(secretKey,
	pixel.WithBaseURL("https://px.vidovo.com"),
	pixel.WithHTTPClient(&http.Client{Timeout: 5 * time.Second}),
)
```

## Example

[`examples/checkout`](examples/checkout/main.go) is a small shop server that reads the buyer at checkout and sends the sale, a refund and a cancellation.

```bash
VIDOVO_PIXEL_SECRET_KEY=vdv_sk_... go run ./examples/checkout
```

## License

[MIT](LICENSE)
