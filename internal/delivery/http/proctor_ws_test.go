package http

import "testing"

func TestValidWebsocketOrigin(t *testing.T) {
	tests := []struct {
		name        string
		origin      string
		requestHost string
		want        bool
	}{
		{name: "missing origin for native client", requestHost: "example.com:8080", want: true},
		{name: "same origin host and port", origin: "http://example.com:8080", requestHost: "example.com:8080", want: true},
		{name: "reject same hostname on other port", origin: "http://example.com:5173", requestHost: "example.com:8080", want: false},
		{name: "loopback frontend", origin: "http://127.0.0.1:5173", requestHost: "127.0.0.1:18080", want: true},
		{name: "localhost loopback alias", origin: "http://localhost:5173", requestHost: "127.0.0.1:18080", want: true},
		{name: "reject cross site", origin: "https://attacker.example", requestHost: "example.com:8080", want: false},
		{name: "reject invalid scheme", origin: "javascript://example.com", requestHost: "example.com:8080", want: false},
		{name: "reject malformed origin", origin: "not a url", requestHost: "example.com:8080", want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := validWebsocketOrigin(test.origin, test.requestHost); got != test.want {
				t.Fatalf("validWebsocketOrigin(%q, %q) = %t, want %t",
					test.origin, test.requestHost, got, test.want)
			}
		})
	}
}
