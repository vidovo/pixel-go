package pixel_test

import (
	"context"
	"net/http/httptest"
	"slices"
	"testing"

	pixel "github.com/vidovo/pixel-go"
)

const visitor = "1.7c9e6679-7425-40de-944b-e07fc1f90ae7.2.1b4e28ba-2fa1-41d2-883f-0016d3cca427.3"

func vidovoFrom(cookies string) string {
	r := httptest.NewRequest("POST", "/checkout", nil)
	if cookies != "" {
		r.Header.Set("Cookie", cookies)
	}
	return pixel.VidovoFromRequest(r)
}

func TestVidovoFromRequest(t *testing.T) {
	tests := []struct {
		name, cookies, want string
	}{
		{
			"a visitor who followed a link",
			"theme=dark; _vdv_visitor=" + visitor + ".1795000600000.cSUMMER_ana.1795000500000; cart=3",
			"1795000600000." + visitor + ".1795000600000.cSUMMER_ana.1795000500000",
		},
		{
			"a visitor kept by the collector",
			"_vdv_kept=" + visitor + ".1795000600000",
			"1795000600000." + visitor + ".1795000600000",
		},
		{
			"the copy seen last and the link followed last",
			"_vdv_visitor=" + visitor + ".1795000700000; _vdv_kept=" + visitor + ".1795000600000.m120210000000000001.1795000500000",
			"1795000700000." + visitor + ".1795000700000.m120210000000000001.1795000500000",
		},
		{"no cookies", "", ""},
		{"not a visitor", "_vdv_visitor=1.not-a-visitor", ""},
		{"tracking off", "_vdv_off=1.o; _vdv_visitor=" + visitor + ".1795000600000", ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := vidovoFrom(test.cookies); got != test.want {
				t.Errorf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestTakesTheCookieValueAsItIs(t *testing.T) {
	server, got := collector(t)
	client := pixel.New(key, pixel.WithBaseURL(server.URL+"/ok"))
	cookie := visitor + ".1795000600000.cSUMMER_ana.1795000500000"
	checkout := "1795000600000." + cookie

	err := client.Send(context.Background(),
		pixel.Conversion{EventName: "purchase", OrderID: "1", Vidovo: cookie},
		&pixel.Conversion{EventName: "purchase", OrderID: "2", Vidovo: checkout},
		pixel.Conversion{EventName: "purchase", OrderID: "3", Vidovo: "not a visitor"},
	)
	if err != nil {
		t.Fatal(err)
	}

	var sent []string
	for _, event := range got.body["events"].([]any) {
		sent = append(sent, event.(map[string]any)["vidovo"].(string))
	}
	if want := []string{checkout, checkout, "not a visitor"}; !slices.Equal(sent, want) {
		t.Errorf("got %q, want %q", sent, want)
	}
}
