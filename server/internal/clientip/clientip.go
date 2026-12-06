// Package clientip finds the address of a client behind reverse proxies.
// The result is only used for the rate limit and is never stored or logged.
package clientip

import (
	"fmt"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"sync"
)

// Resolver trusts forwarded addresses from the configured proxies only.
type Resolver struct{ trusted []netip.Prefix }

// New reads a comma separated list of addresses or CIDR ranges. An empty list
// trusts no proxy.
func New(list string) (Resolver, error) {
	var r Resolver
	for item := range strings.SplitSeq(list, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		p, err := netip.ParsePrefix(item)
		if err != nil {
			addr, addrErr := netip.ParseAddr(item)
			if addrErr != nil {
				return Resolver{}, fmt.Errorf("not an address or range: %q", item)
			}
			p = netip.PrefixFrom(addr, addr.BitLen())
		}
		r.trusted = append(r.trusted, p.Masked())
	}
	return r, nil
}

// Client returns the address of the client. X-Forwarded-For is read from the
// right, because everything left of the first untrusted hop can be made up.
// The result is invalid if the connection has no readable address.
func (r Resolver) Client(req *http.Request) netip.Addr {
	current := parse(req.RemoteAddr)
	if !current.IsValid() || !r.trusts(current) {
		return current
	}
	hops := strings.Split(strings.Join(req.Header.Values("X-Forwarded-For"), ","), ",")
	for _, hop := range slices.Backward(hops) {
		addr := parse(strings.TrimSpace(hop))
		if !addr.IsValid() {
			return current
		}
		current = addr
		if !r.trusts(current) {
			break
		}
	}
	return current
}

func (r Resolver) trusts(addr netip.Addr) bool {
	return slices.ContainsFunc(r.trusted, func(p netip.Prefix) bool { return p.Contains(addr) })
}

// parse accepts an address with or without a port.
func parse(s string) netip.Addr {
	if ap, err := netip.ParseAddrPort(s); err == nil {
		return ap.Addr().Unmap().WithZone("")
	}
	addr, err := netip.ParseAddr(s)
	if err != nil {
		return netip.Addr{}
	}
	return addr.Unmap().WithZone("")
}

// Trusted reports whether the connection comes from a configured proxy.
func (r Resolver) Trusted(req *http.Request) bool { return r.trusts(parse(req.RemoteAddr)) }

// WarnOnUntrustedForwarding calls warn once, the first time a request carries a forwarding header but comes from an
// address that is not a trusted proxy. Behind a reverse proxy that means every visitor has the address of the proxy,
// shares one rate limit, and a few attempts lock everyone out. A direct client can send such a header too, which
// costs one line in the log. The address itself is not passed on, nothing about a client is logged.
func (r Resolver) WarnOnUntrustedForwarding(next http.Handler, warn func()) http.Handler {
	var once sync.Once
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		forwarded := len(req.Header.Values("X-Forwarded-For")) > 0 || len(req.Header.Values("Forwarded")) > 0 || req.Header.Get("X-Real-IP") != ""
		if forwarded && !r.Trusted(req) {
			once.Do(warn)
		}
		next.ServeHTTP(w, req)
	})
}
