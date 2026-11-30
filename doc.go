// Package pixel sends conversions, refunds and cancellations from your
// server to the Vidovo pixel.
//
// Make one [Client] with your pixel's secret key, and send events with
// [Client.Send]:
//
//	import "github.com/vidovo/pixel-go"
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
//
// # The buyer
//
// A conversion is credited to the Vidovo link that brought its buyer. Read
// the buyer at checkout with [VidovoFromRequest], save it with the order,
// and send it in the Vidovo field of the conversion.
//
// # Errors
//
// An answer other than success is an [*Error]. On a 429 or a 503, its
// RetryAfter says how long to wait before sending the same request again.
package pixel
