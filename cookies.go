package pixel

import (
	"net/http"
	"regexp"
	"strconv"
)

const uuid = `[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`

// visitorCookie is a visitor as the pixel keeps them in a cookie: who they
// are and their visit, ending in when they were last seen (group 2), then
// the last Vidovo link they followed with when (group 3, its time in group
// 4).
var visitorCookie = regexp.MustCompile(
	`^(1\.` + uuid + `\.[1-9][0-9]{0,8}\.` + uuid + `\.[0-9]{1,9}\.([0-9]{1,15}))` +
		`(?:\.((?:[mta][0-9]{1,40}|c[0-9A-Za-z_-]{1,64})\.([0-9]{1,15})))?$`)

// VidovoFromRequest is the Vidovo field of a Conversion, read from the
// cookies the pixel keeps on your site. r is a request the visitor's
// browser made to your site, like your checkout. It is "" when the browser
// has no visitor, or tracking is off for it.
//
// It is the text vidovo('checkout') gives the page, so a page needs no code
// to send it.
func VidovoFromRequest(r *http.Request) string {
	for _, off := range r.CookiesNamed("_vdv_off") {
		if off.Value != "" {
			return ""
		}
	}

	// The pixel keeps the visitor twice, and the second copy can be a page
	// behind. It takes the copy seen last, and the link followed last.
	var newest, link []string
	for _, cookie := range append(r.CookiesNamed("_vdv_visitor"), r.CookiesNamed("_vdv_kept")...) {
		kept := visitorCookie.FindStringSubmatch(cookie.Value)
		if kept == nil {
			continue
		}
		if newest == nil || number(kept[2]) > number(newest[2]) {
			newest = kept
		}
		if kept[3] != "" && (link == nil || number(kept[4]) > number(link[4])) {
			link = kept
		}
	}
	if newest == nil {
		return ""
	}

	// vidovo('checkout') puts the time it was written in front, by the
	// visitor's clock. The time they were last seen is that time here.
	vidovo := newest[2] + "." + newest[1]
	if link != nil {
		vidovo += "." + link[3]
	}
	return vidovo
}

// number is digits the pattern took, of which there are 15 at most.
func number(digits string) int64 {
	n, _ := strconv.ParseInt(digits, 10, 64)
	return n
}

// buyer is the Vidovo field of a Conversion as Vidovo reads it. The pixel's
// cookie value, passed as it is, gets the time the buyer was last seen in
// front, as VidovoFromRequest writes it.
func buyer(vidovo string) string {
	if kept := visitorCookie.FindStringSubmatch(vidovo); kept != nil {
		return kept[2] + "." + vidovo
	}
	return vidovo
}
