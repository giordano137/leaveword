package clientip

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClient(t *testing.T) {
	const proxies = "10.0.0.0/8, 2001:db8:ffff::1"
	tests := []struct {
		name, remote string
		forwarded    []string
		want         string
	}{
		{"direct client", "192.0.2.1:5000", nil, "192.0.2.1"},
		{"untrusted peer cannot choose", "192.0.2.1:5000", []string{"198.51.100.7"}, "192.0.2.1"},
		{"one proxy", "10.0.0.1:5000", []string{"198.51.100.7"}, "198.51.100.7"},
		{"made up entry on the left", "10.0.0.1:5000", []string{"203.0.113.9, 198.51.100.7"}, "198.51.100.7"},
		{"two proxies", "10.0.0.1:5000", []string{"198.51.100.7, 10.0.0.2"}, "198.51.100.7"},
		{"several header lines", "10.0.0.1:5000", []string{"203.0.113.9", "198.51.100.7", "10.0.0.2"}, "198.51.100.7"},
		{"entry with port", "10.0.0.1:5000", []string{"198.51.100.7:1234"}, "198.51.100.7"},
		{"IPv6 proxy and client", "[2001:db8:ffff::1]:5000", []string{"2001:db8::5"}, "2001:db8::5"},
		{"IPv4 mapped proxy", "[::ffff:10.0.0.1]:5000", []string{"198.51.100.7"}, "198.51.100.7"},
		{"proxy without header", "10.0.0.1:5000", nil, "10.0.0.1"},
		{"broken entry", "10.0.0.1:5000", []string{"198.51.100.7, nonsense, 10.0.0.2"}, "10.0.0.2"},
		{"only proxies", "10.0.0.1:5000", []string{"10.0.0.3, 10.0.0.2"}, "10.0.0.3"},
	}
	r, err := New(proxies)
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := &http.Request{RemoteAddr: tt.remote, Header: http.Header{"X-Forwarded-For": tt.forwarded}}
			if got := r.Client(req).String(); got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}

func TestNoProxyByDefault(t *testing.T) {
	r, err := New("")
	if err != nil {
		t.Fatal(err)
	}
	req := &http.Request{RemoteAddr: "10.0.0.1:5000", Header: http.Header{"X-Forwarded-For": {"198.51.100.7"}}}
	if got := r.Client(req).String(); got != "10.0.0.1" {
		t.Errorf("got %s", got)
	}
}

func TestBadConfiguration(t *testing.T) {
	if _, err := New("10.0.0.0/8, traefik"); err == nil {
		t.Error("accepted a host name")
	}
}

func TestWarnOnUntrustedForwarding(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) })
	request := func(remote string, headers ...string) *http.Request {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = remote
		for i := 0; i+1 < len(headers); i += 2 {
			r.Header.Add(headers[i], headers[i+1])
		}
		return r
	}
	for name, c := range map[string]struct {
		trusted string
		req     *http.Request
		warns   int
	}{
		"no proxy and no header":     {"", request("192.0.2.10:1000"), 0},
		"a proxy that is not listed": {"", request("10.0.0.5:1000", "X-Forwarded-For", "203.0.113.7"), 1},
		"another header of the kind": {"", request("10.0.0.5:1000", "X-Real-IP", "203.0.113.7"), 1},
		"the listed proxy":           {"10.0.0.0/24", request("10.0.0.5:1000", "X-Forwarded-For", "203.0.113.7"), 0},
		"another proxy than listed":  {"10.0.0.0/24", request("172.18.0.2:1000", "X-Forwarded-For", "203.0.113.7"), 1},
	} {
		r, err := New(c.trusted)
		if err != nil {
			t.Fatal(err)
		}
		warned := 0
		h := r.WarnOnUntrustedForwarding(ok, func() { warned++ })
		// Asked three times, it says it once.
		for range 3 {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, c.req)
			if w.Code != 204 {
				t.Errorf("%s: the request did not go through: %d", name, w.Code)
			}
		}
		if warned != c.warns {
			t.Errorf("%s: warned %d times, want %d", name, warned, c.warns)
		}
	}
}
