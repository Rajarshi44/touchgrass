package app

import (
	"strings"
	"testing"

	"github.com/Rajarshi44/touchgrass/internal/store"
)

// Without an AI the offer's own words still give the pay, the start and the day to answer.
func TestOfferWithoutAI(t *testing.T) {
	a := newApp(t, "http://127.0.0.1:1")
	for _, c := range []struct{ text, pay, start, by string }{
		{"We are pleased to offer you the position, starting on 1 March 2027.\nYour gross salary will be 41,000 euro a year, paid monthly.\nIf you leave within 36 months you must repay 14,000 euro.\nPlease sign and return this letter by 15 January 2027.",
			"41,000 euro a year", "1 March 2027", "15 January 2027"},
		{"Your stipend is INR 45,000 per month. You must repay 90,000 if you leave. Let us know by January 9th. We look forward to working with you.", "INR 45,000 per month", "", "January 9th"},
		{"We would like you to join us. The salary will be discussed. If you leave early you owe 5,000 euro. Take the time you need to decide.", "", "", ""},
	} {
		o, err := a.saveOffer(store.Job{ID: "x"}, OfferCheck{}, c.text)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(o.Pay, c.pay) || (c.pay == "") != (o.Pay == "") || o.Start != c.start || o.Deadline != c.by {
			t.Errorf("pay %q, start %q, by %q; want %q, %q, %q", o.Pay, o.Start, o.Deadline, c.pay, c.start, c.by)
		}
	}
}
