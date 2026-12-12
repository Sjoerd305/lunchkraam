package middleware

import (
	"net"
	"net/http"

	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httprate"
)

// ClientIP resolves the client IP once per request and replaces chi's deprecated
// RealIP middleware, which trusted True-Client-IP / X-Real-IP / X-Forwarded-For from
// anyone (IP spoofing, GO-2026-5774/5775/5777).
//
// With trustProxy, the client IP is read from header (one value, overwritten by the
// proxy on every request, e.g. CF-Connecting-IP) but only when the TCP peer lies in
// trustedCIDRs (see config.DefaultTrustedProxyCIDRs). Otherwise the TCP peer address
// is used, so clients that reach the published port directly cannot spoof their IP.
//
// The resolved IP is available via chimw.GetClientIP and is also written to
// r.RemoteAddr so request logging and other RemoteAddr readers see the real client.
// Panics at startup if a CIDR is invalid (config.Load validates them first).
func ClientIP(trustProxy bool, header string, trustedCIDRs []string) func(http.Handler) http.Handler {
	resolve := chimw.ClientIPFromRemoteAddr
	if trustProxy {
		resolve = chimw.ClientIPFromHeader(header, trustedCIDRs...)
	}
	return func(next http.Handler) http.Handler {
		return resolve(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if ip := chimw.GetClientIP(r.Context()); ip != "" {
				r.RemoteAddr = ip
			}
			next.ServeHTTP(w, r)
		}))
	}
}

// KeyByClientIP is an httprate key func using the IP resolved by ClientIP.
func KeyByClientIP(r *http.Request) (string, error) {
	if ip := chimw.GetClientIP(r.Context()); ip != "" {
		return httprate.CanonicalizeIP(ip), nil
	}
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}
	return httprate.CanonicalizeIP(ip), nil
}
