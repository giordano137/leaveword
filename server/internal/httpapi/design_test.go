package httpapi

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/giordano137/quietform/server/internal/design"
)

func TestPublishedDesignIsServed(t *testing.T) {
	h, s, _ := setup(t, 10)
	svg := `<svg xmlns="http://www.w3.org/2000/svg"/>`
	err := s.Publish(context.Background(), "f1", design.Input{
		Design: design.Design{Title: "Hi", Accent: "#243b30", WidgetLogo: true, Intents: map[string]design.Intent{"idea": {Question: "Which?"}}},
		Logo:   &design.Logo{Type: "image/svg+xml", Hash: "abc", Data: []byte(svg)},
	})
	if err != nil {
		t.Fatal(err)
	}

	w := send(h, "GET", "/api/v1/forms/f1", site, "", "")
	var got settings
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Title != "Hi" || got.Accent != "#243b30" || got.Intents[0].Question != "Which?" || got.Logo != "v1/logos/f1/abc" {
		t.Errorf("settings = %+v", got)
	}

	logo := send(h, "GET", "/"+got.Logo, "", "", "")
	if logo.Code != 200 || logo.Body.String() != svg || !strings.Contains(logo.Header().Get("Content-Security-Policy"), "sandbox") {
		t.Errorf("logo: %d %v", logo.Code, logo.Header())
	}
	if old := send(h, "GET", "/v1/logos/f1/other", "", "", ""); old.Code != 404 {
		t.Errorf("wrong hash: %d", old.Code)
	}

	// Without asking for it, the embedded form gets no logo.
	if err := s.Publish(context.Background(), "f1", design.Input{Logo: &design.Logo{Type: "image/svg+xml", Hash: "abc", Data: []byte(svg)}}); err != nil {
		t.Fatal(err)
	}
	if w := send(h, "GET", "/api/v1/forms/f1", site, "", ""); strings.Contains(w.Body.String(), "logo") {
		t.Errorf("logo sent although not asked for: %s", w.Body.String())
	}
}
