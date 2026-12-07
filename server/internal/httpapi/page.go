package httpapi

import (
	"errors"
	"html/template"
	"net/http"
	"net/url"
	"strings"

	"github.com/giordano137/leaveword/server/internal/storage"
)

// The form page (decision 0012, ADR 0020): the widget alone on a page of this server, for a
// link in an email or where no script can be added.

type pageSettings struct {
	Layout  string `json:"layout,omitempty"` // "centered", empty: two columns
	Lead    string `json:"lead,omitempty"`
	Trust   bool   `json:"trust"`
	Imprint string `json:"imprint,omitempty"`
	Privacy string `json:"privacy,omitempty"`
}

// fromPage reports whether a request comes from the form page of this server.
func (a *API) fromPage(r *http.Request, form storage.Form) bool {
	if a.Own == "" || !form.PageEnabled {
		return false
	}
	origin := r.Header.Get("Origin")
	return origin == a.Own || origin == "" && r.Header.Get("Sec-Fetch-Site") == "same-origin"
}

// Search engines are asked to stay away: a public form attracts spam.
var pageTemplate = template.Must(template.New("page").Parse(`<!doctype html>
<html lang="{{.Lang}}">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<meta name="robots" content="noindex">
<title>{{.Title}}</title>
<meta property="og:type" content="website">
<meta property="og:title" content="{{.Title}}">
<meta property="og:url" content="{{.URL}}">
{{with .Description}}<meta name="description" content="{{.}}">
<meta property="og:description" content="{{.}}">
{{end}}{{with .Image}}<meta property="og:image" content="{{.}}">
{{end}}{{with .Icon}}<link rel="icon" href="{{.}}">
{{end}}<link rel="stylesheet" href="../v1/page.css">
<script type="module" src="../v1/widget.js"></script>
</head>
<body>
<main><leave-word form="{{.ID}}" page></leave-word></main>
</body>
</html>
`))

const pagePolicy = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; " +
	"connect-src 'self'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'"

// pageLanguage is "de" or "en". ?lang= decides, so that a link from a page in one
// language opens the form in it. Without a valid value the browser's language
// counts. Other values are ignored, nothing of the query reaches the page.
func pageLanguage(r *http.Request) string {
	switch r.URL.Query().Get("lang") {
	case "de":
		return "de"
	case "en":
		return "en"
	}
	if strings.HasPrefix(strings.ToLower(r.Header.Get("Accept-Language")), "de") {
		return "de"
	}
	return "en"
}

func (a *API) page(w http.ResponseWriter, r *http.Request) {
	form, err := a.Store.Form(r.Context(), r.PathValue("id"))
	if errors.Is(err, storage.ErrNotFound) {
		var id string
		if id, err = a.Store.FormBySlug(r.Context(), r.PathValue("id")); err == nil {
			form, err = a.Store.Form(r.Context(), id)
		}
	}
	if err != nil && !errors.Is(err, storage.ErrNotFound) {
		a.Log.Error("load form", "error", err)
		reply(w, http.StatusInternalServerError, "internal")
		return
	}
	// Switched off looks like a form that does not exist.
	if err != nil || !form.PageEnabled || a.Own == "" {
		http.NotFound(w, r)
		return
	}
	lang, title := pageLanguage(r), "Feedback"
	// The greeting, not the name: that one was chosen for the dashboard.
	if form.Design.Title != "" {
		title = form.Design.Title
	}
	name := form.Slug
	if name == "" {
		name = form.ID
	}
	data := map[string]string{"Lang": lang, "Title": title, "ID": form.ID, "URL": a.Own + "/f/" + name,
		"Description": form.Design.PageLead}
	if data["Description"] == "" {
		data["Description"] = form.Design.Lead
	}
	if form.LogoHash != "" {
		logo, err := a.Store.Logo(r.Context(), form.ID, form.LogoHash)
		if err != nil {
			a.Log.Error("load logo", "error", err)
		} else {
			data["Icon"] = "../v1/logos/" + url.PathEscape(form.ID) + "/" + form.LogoHash
			// Chats and social networks show no SVG in their previews.
			if logo.Type != "image/svg+xml" {
				data["Image"] = a.Own + "/v1/logos/" + url.PathEscape(form.ID) + "/" + form.LogoHash
			}
		}
	}
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Security-Policy", pagePolicy)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Strict-Transport-Security", "max-age=31536000")
	h.Set("Cache-Control", "no-cache")
	h.Set("Vary", "Accept-Language")
	if err := pageTemplate.Execute(w, data); err != nil {
		a.Log.Error("write form page", "error", err)
	}
}

func (a *API) pageStyle(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=300")
	_, _ = w.Write([]byte(`:root{color-scheme:light dark}body{margin:0;font-family:"Avenir Next",Avenir,"Segoe UI",system-ui,sans-serif}`))
}
