package awdl

import (
	"errors"
	"testing"
)

func TestNormalizeNetwork(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"tcp", "tcp6"},
		{"tcp6", "tcp6"},
		{"udp", "udp6"},
		{"udp6", "udp6"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := normalizeNetwork(tt.input)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestUnsupportedNetwork(t *testing.T) {
	for _, network := range []string{
		"tcp4", "udp4", "unix", "ip6", "",
	} {
		t.Run(network, func(t *testing.T) {
			_, err := normalizeNetwork(network)
			if !errors.Is(err, ErrUnsupportedNetwork) {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestNormalizeAddr(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"[fe80::1]:80", "[fe80::1%awdl0]:80"},
		{"[fe80::1%awdl0]:80", "[fe80::1%awdl0]:80"},
		{"[ff02::1]:80", "[ff02::1%awdl0]:80"},
		{"[::]:80", "[::]:80"},
		{"[2001:db8::1]:80", "[2001:db8::1]:80"},
		{":80", ":80"},
		{"studio.local:80", "studio.local:80"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := normalizeAddr(tt.input)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestInvalidAddr(t *testing.T) {
	for _, addr := range []string{
		"127.0.0.1:80",
		"[::ffff:127.0.0.1]:80",
		"[fe80::1%en0]:80",
		"fe80::1",
		"localhost",
	} {
		t.Run(addr, func(t *testing.T) {
			if _, err := normalizeAddr(addr); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}
