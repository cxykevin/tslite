// Command custom-tls serves HTTPS on the tailnet with a caller-provided
// certificate. Use examples/http-server when you want Tailscale to issue the
// certificate automatically.
//
// Usage:
//
//	TS_AUTHKEY=tskey-auth-... go run ./examples/custom-tls \
//	    -cert cert.pem -key key.pem -listen :8443
package main

import (
	"crypto/tls"
	"flag"
	"log"
	"net/http"
	"os"

	"github.com/cxykevin/tslite"
)

func main() {
	var (
		certFile = flag.String("cert", "cert.pem", "PEM certificate file")
		keyFile  = flag.String("key", "key.pem", "PEM private key file")
		hostname = flag.String("hostname", "tslite-tls", "Tailscale hostname")
		listen   = flag.String("listen", ":8443", "listen address on the tailnet")
		stateDir = flag.String("dir", os.Getenv("TS_STATE_DIR"), "state directory")
	)
	flag.Parse()

	cert, err := tls.LoadX509KeyPair(*certFile, *keyFile)
	if err != nil {
		log.Fatalf("load certificate: %v", err)
	}

	srv := &tslite.Server{
		Hostname: *hostname,
		Dir:      *stateDir,
		AuthKey:  os.Getenv("TS_AUTHKEY"),
	}
	srv.SetLogger(log.Default())
	srv.AuthURL = func(url string) {
		log.Printf("open this URL to authenticate the node: %s", url)
	}
	defer srv.Close()

	ln, err := srv.ListenTLSConfig("tcp", *listen, &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
	})
	if err != nil {
		log.Fatalf("ListenTLSConfig %s: %v", *listen, err)
	}

	log.Printf("serving HTTPS with a custom certificate on %s", *listen)
	log.Fatal(http.Serve(ln, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte("hello over HTTPS from tslite\n"))
	})))
}
