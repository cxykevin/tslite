// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package tslite

import (
	"strings"
	"testing"
)

type countingLogger struct {
	last string
	n    int
}

func (l *countingLogger) Printf(format string, args ...any) {
	l.n++
	l.last = format
}

func TestSetLogger(t *testing.T) {
	s := &Server{}
	l := &countingLogger{}
	s.SetLogger(l)
	s.logf("hello %d", 1)
	if l.n != 1 {
		t.Fatalf("logger calls = %d, want 1", l.n)
	}
	if s.Logf == nil || s.UserLogf == nil {
		t.Fatal("SetLogger did not populate Logf and UserLogf")
	}
}

func TestSetLoggerNilIsIgnored(t *testing.T) {
	s := &Server{}
	s.SetLogger(nil)
	if s.Logf != nil || s.UserLogf != nil {
		t.Fatal("SetLogger(nil) changed loggers")
	}
}

func TestListenTLSConfigRejectsNonTCP(t *testing.T) {
	s := &Server{}
	_, err := s.ListenTLSConfig("udp", ":0", nil)
	if err == nil || !strings.Contains(err.Error(), "only tcp") {
		t.Fatalf("ListenTLSConfig(udp) error = %v, want only tcp", err)
	}
}

func TestTSLiteConfigDefaults(t *testing.T) {
	var c TSLiteConfig
	if got := c.userAgent(); got != "tslite" {
		t.Errorf("userAgent() = %q, want tslite", got)
	}
	domains := c.trustedDomains()
	if len(domains) != 2 || domains[0] != "tailscale.com" || domains[1] != "tailscale.io" {
		t.Errorf("trustedDomains() = %v", domains)
	}

	c.UserAgent = "custom"
	c.TrustedDomains = []string{"example.com"}
	if got := c.userAgent(); got != "custom" {
		t.Errorf("userAgent() = %q, want custom", got)
	}
	if got := c.trustedDomains(); len(got) != 1 || got[0] != "example.com" {
		t.Errorf("trustedDomains() = %v", got)
	}
}

func TestServerAuthURLField(t *testing.T) {
	var got string
	s := &Server{AuthURL: func(u string) { got = u }}
	s.AuthURL("https://login.example")
	if got != "https://login.example" {
		t.Fatalf("AuthURL callback got %q", got)
	}
}
