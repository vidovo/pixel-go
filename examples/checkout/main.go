// Command checkout is a small shop server that sends its sales, refunds and
// cancellations to Vidovo.
//
//	VIDOVO_PIXEL_SECRET_KEY=vdv_sk_... go run ./examples/checkout
package main

import (
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"

	"github.com/vidovo/pixel-go"
)

type order struct {
	total  float64
	vidovo string
}

func main() {
	client := pixel.New(os.Getenv("VIDOVO_PIXEL_SECRET_KEY"))

	var (
		mu     sync.Mutex
		orders = map[string]order{}
		next   = 5000
	)

	// The visitor's browser posts the checkout, with the pixel's cookies.
	// Who the buyer was is read now and kept with the order.
	http.HandleFunc("POST /checkout", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		next++
		id := strconv.Itoa(next)
		orders[id] = order{total: 80.00, vidovo: pixel.VidovoFromRequest(r)}
		mu.Unlock()
		w.Write([]byte(id))
	})

	// The payment provider says the order is paid. No browser is behind this
	// request, so the buyer comes from the order.
	http.HandleFunc("POST /orders/{id}/paid", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		mu.Lock()
		o := orders[id]
		mu.Unlock()

		err := client.Send(r.Context(), pixel.Conversion{
			EventName: "purchase",
			OrderID:   id,
			Value:     o.total,
			Currency:  "USD",
			Vidovo:    o.vidovo,
		})
		reply(w, err)
	})

	http.HandleFunc("POST /orders/{id}/refunded", func(w http.ResponseWriter, r *http.Request) {
		total, _ := strconv.ParseFloat(r.FormValue("refunded_total"), 64)
		err := client.Send(r.Context(), pixel.Refund{
			OrderID:       r.PathValue("id"),
			RefundedTotal: total,
			Currency:      "USD",
		})
		reply(w, err)
	})

	http.HandleFunc("POST /orders/{id}/cancelled", func(w http.ResponseWriter, r *http.Request) {
		err := client.Send(r.Context(), pixel.Cancellation{OrderID: r.PathValue("id")})
		reply(w, err)
	})

	log.Fatal(http.ListenAndServe(":8080", nil))
}

func reply(w http.ResponseWriter, err error) {
	if err != nil {
		log.Print(err)
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
