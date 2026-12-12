package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Same ranges as config.DefaultTrustedProxyCIDRs.
var testTrustedCIDRs = []string{"127.0.0.0/8", "::1/128", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7"}

func TestClientIP(t *testing.T) {
	tests := []struct {
		name       string
		trustProxy bool
		remoteAddr string
		headers    map[string]string
		want       string
	}{
		{
			name:       "proxy via docker gateway: CF-Connecting-IP used",
			trustProxy: true,
			remoteAddr: "172.25.0.1:51234",
			headers:    map[string]string{"CF-Connecting-IP": "203.0.113.7"},
			want:       "203.0.113.7",
		},
		{
			name:       "direct public client cannot spoof CF-Connecting-IP",
			trustProxy: true,
			remoteAddr: "198.51.100.9:40000",
			headers:    map[string]string{"CF-Connecting-IP": "203.0.113.7"},
			want:       "198.51.100.9",
		},
		{
			name:       "X-Forwarded-For and X-Real-IP are ignored",
			trustProxy: true,
			remoteAddr: "172.25.0.1:51234",
			headers: map[string]string{
				"CF-Connecting-IP": "203.0.113.7",
				"X-Forwarded-For":  "1.2.3.4",
				"X-Real-IP":        "5.6.7.8",
				"True-Client-IP":   "9.9.9.9",
			},
			want: "203.0.113.7",
		},
		{
			name:       "trust disabled: header ignored even from private peer",
			trustProxy: false,
			remoteAddr: "172.25.0.1:51234",
			headers:    map[string]string{"CF-Connecting-IP": "203.0.113.7"},
			want:       "172.25.0.1",
		},
		{
			name:       "IPv6 client via proxy",
			trustProxy: true,
			remoteAddr: "127.0.0.1:1",
			headers:    map[string]string{"CF-Connecting-IP": "2001:db8::1"},
			want:       "2001:db8::1",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotRemote, gotKey string
			h := ClientIP(tc.trustProxy, "CF-Connecting-IP", testTrustedCIDRs)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotRemote = r.RemoteAddr
				gotKey, _ = KeyByClientIP(r)
			}))
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.RemoteAddr = tc.remoteAddr
			for k, v := range tc.headers {
				req.Header.Set(k, v)
			}
			h.ServeHTTP(httptest.NewRecorder(), req)
			if gotRemote != tc.want {
				t.Errorf("RemoteAddr = %q, want %q", gotRemote, tc.want)
			}
			if gotKey == "" {
				t.Errorf("KeyByClientIP returned empty key")
			}
		})
	}
}
