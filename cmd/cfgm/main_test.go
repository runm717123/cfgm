package main

import (
	"bytes"
	"io"
	"net/http"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return fn(request)
}

func TestVersionWithoutTerminalOrConfiguration(t *testing.T) {
	transport := http.DefaultTransport
	var requested string
	http.DefaultTransport = roundTripFunc(func(request *http.Request) (*http.Response, error) {
		requested = request.Method + " " + request.URL.String()
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(bytes.NewBufferString("dummy")), Request: request}, nil
	})
	t.Cleanup(func() { http.DefaultTransport = transport })

	var output bytes.Buffer
	err := run([]string{"--version"}, func(key string) string {
		t.Fatalf("--version accessed configuration environment variable %s", key)
		return ""
	}, nil, &output)
	if err != nil {
		t.Fatal(err)
	}
	if got := output.String(); got != "cfgm dev\n" {
		t.Fatalf("version output = %q", got)
	}
	if requested != "GET https://example.com/" {
		t.Fatalf("version fetch = %q", requested)
	}
}
