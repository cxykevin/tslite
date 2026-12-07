// Copyright (c) Tailscale Inc & contributors
// SPDX-License-Identifier: BSD-3-Clause

package fallbacknames

import "testing"

func TestIsTrustedHost(t *testing.T) {
	tests := []struct {
		host    string
		domains []string
		want    bool
	}{
		{"tailscale.com", nil, true},
		{"derp10.tailscale.com", nil, true},
		{"x.tailscale.io", nil, true},
		{"example.com", nil, false},
		{"example.com", []string{"example.com"}, true},
		{"a.example.com", []string{".Example.COM."}, true},
		{"notexample.com", []string{"example.com"}, false},
		{"", nil, false},
		{"bad host", nil, false},
	}
	for _, tt := range tests {
		if got := IsTrustedHost(tt.host, tt.domains); got != tt.want {
			t.Errorf("IsTrustedHost(%q, %v) = %v, want %v", tt.host, tt.domains, got, tt.want)
		}
	}
}

func TestSetTrustedDomains(t *testing.T) {
	t.Cleanup(func() { SetTrustedDomains(nil) })

	SetTrustedDomains([]string{"example.com"})
	if !IsTailscaleHost("login.example.com") {
		t.Error("custom domain not accepted")
	}
	if IsTailscaleHost("login.tailscale.com") {
		t.Error("default domain still accepted after override")
	}

	SetTrustedDomains(nil)
	if !IsTailscaleHost("login.tailscale.com") {
		t.Error("default domain not restored")
	}
}
