// Command http-server embeds a Tailscale node in a Go process and forwards
// HTTP(S) traffic, including WebSocket upgrades, to a local upstream service.
//
// Usage:
//
//	TS_AUTHKEY=tskey-auth-... go run ./examples/http-server \
//	    -hostname my-service -listen :8080 -upstream http://127.0.0.1:3000
//
// The listener is only reachable over the tailnet. With -tls, the listener
// serves HTTPS using a certificate issued by Tailscale (MagicDNS and HTTPS
// must be enabled in the admin console).
package main

import (
	"context"
	"crypto/tls"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cxykevin/tslite"
)

func main() {
	var (
		hostname = flag.String("hostname", envOr("TS_HOSTNAME", "tslite-http"), "Tailscale hostname")
		listen   = flag.String("listen", envOr("TS_LISTEN_ADDR", ":8080"), "listen address on the tailnet")
		upstream = flag.String("upstream", envOr("TS_UPSTREAM", "http://127.0.0.1:3000"), "upstream HTTP(S) URL")
		stateDir = flag.String("dir", os.Getenv("TS_STATE_DIR"), "state directory (empty: user config dir)")
		useTLS   = flag.Bool("tls", false, "serve HTTPS with a Tailscale-issued certificate")
		verbose  = flag.Bool("verbose", false, "enable verbose backend logging")
	)
	flag.Parse()

	target, err := url.Parse(*upstream)
	if err != nil || target.Scheme == "" || target.Host == "" {
		log.Fatalf("-upstream %q is not a valid absolute URL", *upstream)
	}

	srv := &tslite.Server{
		Hostname: *hostname,
		Dir:      *stateDir,
		AuthKey:  envOr("TS_AUTHKEY", os.Getenv("TS_AUTH_KEY")),
	}
	srv.UserLogf = log.Printf
	srv.AuthURL = func(url string) {
		log.Printf("open this URL to authenticate the node: %s", url)
	}
	if *verbose {
		srv.Logf = log.Printf
	}
	defer srv.Close()

	// Wait until the node is running. On first run, tsnet prints the
	// authentication URL through UserLogf; open it once to enroll the node.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	st, err := srv.Up(ctx)
	if err != nil {
		log.Fatalf("bring up tailnet node: %v", err)
	}
	ip4, _ := srv.TailscaleIPs()
	log.Printf("node up: hostname=%s ip=%s dns=%s", *hostname, ip4, st.Self.DNSName)

	proxy := newProxy(target)

	var ln net.Listener
	if *useTLS {
		ln, err = srv.ListenTLS("tcp", *listen)
		if err != nil {
			log.Fatalf("ListenTLS %s: %v", *listen, err)
		}
		log.Printf("serving HTTPS on %s", *listen)
	} else {
		ln, err = srv.Listen("tcp", *listen)
		if err != nil {
			log.Fatalf("Listen %s: %v", *listen, err)
		}
		log.Printf("serving HTTP on %s", *listen)
	}

	httpSrv := &http.Server{
		Handler:           proxy,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}

	errc := make(chan error, 1)
	go func() {
		if err := httpSrv.Serve(ln); err != nil && err != http.ErrServerClosed {
			errc <- err
		}
	}()

	sigc := make(chan os.Signal, 1)
	signal.Notify(sigc, syscall.SIGINT, syscall.SIGTERM)
	select {
	case err := <-errc:
		log.Printf("serve: %v", err)
	case sig := <-sigc:
		log.Printf("got %v, shutting down", sig)
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	_ = httpSrv.Shutdown(shutdownCtx)
}

// newProxy returns a reverse proxy that streams responses and transparently
// forwards WebSocket upgrades (net/http/httputil handles 101 Switching
// Protocols since Go 1.12).
func newProxy(target *url.URL) *httputil.ReverseProxy {
	return &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			r.SetXForwarded()
		},
		// Negative values flush every write; required for SSE and long-lived
		// streaming responses.
		FlushInterval: -1,
		Transport: &http.Transport{
			Proxy:                 http.ProxyFromEnvironment,
			ForceAttemptHTTP2:     true,
			MaxIdleConns:          100,
			IdleConnTimeout:       90 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
			// Keep the upstream TLS floor explicit; WebSocket upgrades still
			// pass through the standard transport.
			TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			log.Printf("proxy %s %s: %v", r.Method, r.URL.String(), err)
			w.WriteHeader(http.StatusBadGateway)
			fmt.Fprintf(w, "upstream error: %v\n", err)
		},
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
