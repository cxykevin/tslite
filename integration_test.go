//go:build integration

package tslite

import (
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"testing"
	"time"
)

// TestHTTPRoundTrip brings up a real tailnet node and fetches a listener over
// its Tailscale IP. It requires TS_AUTHKEY (or an already-enrolled state dir)
// and is skipped otherwise.
//
//	go test -tags=integration -run TestHTTPRoundTrip .
func TestHTTPRoundTrip(t *testing.T) {
	key := os.Getenv("TS_AUTHKEY")
	if key == "" {
		t.Skip("TS_AUTHKEY not set")
	}

	hostname := os.Getenv("TS_HOSTNAME")
	if hostname == "" {
		hostname = "tslite-integration"
	}
	s := &Server{
		Hostname: hostname,
		AuthKey:  key,
		Dir:      t.TempDir(),
	}
	s.SetLogger(testLogger{t})
	defer s.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	if _, err := s.Up(ctx); err != nil {
		t.Fatalf("Up: %v", err)
	}

	ln, err := s.Listen("tcp", ":0")
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	defer ln.Close()

	go http.Serve(ln, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "ok")
	}))

	ip4, _ := s.TailscaleIPs()
	if !ip4.IsValid() {
		t.Fatal("no Tailscale IPv4 address")
	}
	_, port, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		t.Fatalf("listener address %q: %v", ln.Addr(), err)
	}
	url := "http://" + net.JoinHostPort(ip4.String(), port)

	client := s.HTTPClient()
	client.Timeout = 30 * time.Second
	res, err := client.Get(url)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if got := string(body); got != "ok" {
		t.Fatalf("body = %q, want ok", got)
	}
}

type testLogger struct{ t *testing.T }

func (l testLogger) Printf(format string, args ...any) {
	l.t.Logf(format, args...)
}
