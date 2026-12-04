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

func TestServerAuthURLField(t *testing.T) {
	var got string
	s := &Server{AuthURL: func(u string) { got = u }}
	s.AuthURL("https://login.example")
	if got != "https://login.example" {
		t.Fatalf("AuthURL callback got %q", got)
	}
}
