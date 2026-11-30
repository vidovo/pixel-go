package pixel

import (
	"encoding/json"
	"time"
)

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
	// Vidovo is the buyer: what VidovoFromRequest read, the text
	// vidovo('checkout') gave your page, or the pixel's _vdv_visitor cookie
	// value as it is.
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
	e.Vidovo = buyer(e.Vidovo)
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
