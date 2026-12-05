package design

import (
	"encoding/base64"
	"strings"
	"testing"
)

func data(kind, content string) string {
	return "data:" + kind + ";base64," + base64.StdEncoding.EncodeToString([]byte(content))
}

func TestParse(t *testing.T) {
	good := `{"title":"Hi","accent":"#243b30","intents":{"idea":{"question":"Which?"}},"roles":["ISB"],"logo":"` +
		data("image/svg+xml", `<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg"/>`) + `"}`
	in, err := Parse(strings.NewReader(good))
	if err != nil || in.Design.Title != "Hi" || in.Logo == nil || len(in.Logo.Hash) != 16 || len(in.Roles) != 1 {
		t.Fatalf("in = %+v, err = %v", in, err)
	}
	bad := map[string]string{
		"unknown field":  `{"colour":"red"}`,
		"two values":     `{}{}`,
		"css injection":  `{"accent":"red;x:url(y)"}`,
		"unknown intent": `{"intents":{"spam":{}}}`,
		"control char":   `{"title":"a\u001b"}`,
		"long title":     `{"title":"` + strings.Repeat("x", 121) + `"}`,
		"repeated role":  `{"roles":["a","a"]}`,
		"remote logo":    `{"logo":"https://a.example/x.png"}`,
		"html as svg":    `{"logo":"` + data("image/svg+xml", "<html/>") + `"}`,
		"fake png":       `{"logo":"` + data("image/png", "<svg/>") + `"}`,
		"huge logo":      `{"logo":"` + data("image/png", "\x89PNG\r\n\x1a\n"+strings.Repeat("x", MaxLogo)) + `"}`,
	}
	for name, doc := range bad {
		if _, err := Parse(strings.NewReader(doc)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
