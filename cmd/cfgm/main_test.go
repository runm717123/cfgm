package main

import (
	"bytes"
	"testing"
)

func TestVersionWithoutTerminalOrConfiguration(t *testing.T) {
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
}
