//go:build !appengine
// +build !appengine

package gwu

import "testing"

func TestBrowserURL(t *testing.T) {
	for _, tt := range []struct{ addr, want string }{
		{"0.0.0.0:3434", "127.0.0.1:3434"},
		{"[::]:3434", "[::1]:3434"},
		{":3434", "localhost:3434"},
		{"example.org:3434", "example.org:3434"},
		{"192.0.2.1:3434", "192.0.2.1:3434"},
	} {
		s := newServerImpl("guitest", tt.addr, "", "")
		if got, want := s.browserURL(), "http://"+tt.want+"/guitest/"; got != want {
			t.Errorf("%s: got %q, want %q", tt.addr, got, want)
		}
		if s.addr != tt.addr || s.AppURL() != "http://"+tt.addr+"/guitest/" {
			t.Errorf("browser URL changed server address for %s", tt.addr)
		}
	}
	s := newServerImpl("guitest", "0.0.0.0:4443", "cert", "key")
	if got := s.browserURL(); got != "https://127.0.0.1:4443/guitest/" {
		t.Errorf("unexpected HTTPS URL: %s", got)
	}
}
