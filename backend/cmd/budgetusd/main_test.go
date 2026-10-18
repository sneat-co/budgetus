package main

import (
	"errors"
	"net/http"
	"os"
	"testing"
)

func TestMain_DefaultAddr(t *testing.T) {
	_ = os.Unsetenv("BUDGETUS_ADDR")
	oldServe := listenAndServe
	oldFatal := logFatalf
	defer func() {
		listenAndServe = oldServe
		logFatalf = oldFatal
	}()

	var capturedAddr string
	listenAndServe = func(addr string, handler http.Handler) error {
		capturedAddr = addr
		return nil
	}

	main()

	if capturedAddr != ":8080" {
		t.Fatalf("expected addr :8080, got %q", capturedAddr)
	}
}

func TestMain_CustomAddrAndError(t *testing.T) {
	t.Setenv("BUDGETUS_ADDR", ":9090")
	oldServe := listenAndServe
	oldFatal := logFatalf
	defer func() {
		listenAndServe = oldServe
		logFatalf = oldFatal
	}()

	var fatalCalled bool
	listenAndServe = func(addr string, handler http.Handler) error {
		return errors.New("server crash")
	}
	logFatalf = func(format string, v ...any) {
		fatalCalled = true
	}

	main()

	if !fatalCalled {
		t.Fatal("expected logFatalf to be called")
	}
}
