package main

import (
	"os"
	"strings"
	"testing"

	"github.com/sbolen/homeward/internal/app"
)

func TestIsLoopbackAddr(t *testing.T) {
	for _, addr := range []string{"127.0.0.1:8787", "localhost:8787", "[::1]:8787"} {
		if !isLoopbackAddr(addr) {
			t.Errorf("isLoopbackAddr(%q) = false, want true", addr)
		}
	}
	for _, addr := range []string{"0.0.0.0:8787", ":8787", "[::]:8787", "192.168.1.10:8787"} {
		if isLoopbackAddr(addr) {
			t.Errorf("isLoopbackAddr(%q) = true, want false", addr)
		}
	}
}

func TestRunRefusesNonLoopbackWithoutAuth(t *testing.T) {
	tmp := t.TempDir()
	err := run("0.0.0.0:8787", tmp+"/data", tmp+"/photos", "", "", 0, app.AuthConfig{Mode: app.AuthModeNone})
	if err == nil || !strings.Contains(err.Error(), "authentication is required") {
		t.Fatalf("non-loopback without auth error = %v", err)
	}
	if _, statErr := os.Stat(tmp + "/data"); !os.IsNotExist(statErr) {
		t.Fatalf("server created data before refusing insecure bind: %v", statErr)
	}
}

func TestInvalidAuthModeRejected(t *testing.T) {
	tmp := t.TempDir()
	err := run("127.0.0.1:8787", tmp+"/data", tmp+"/photos", "", "", 0, app.AuthConfig{Mode: "unknown"})
	if err == nil || !strings.Contains(err.Error(), "unsupported") {
		t.Fatalf("invalid auth mode error = %v", err)
	}
}
