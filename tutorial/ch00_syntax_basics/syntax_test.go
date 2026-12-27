package main

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func TestParsePort(t *testing.T) {
	port, err := parsePort("443")
	if err != nil || port != 443 {
		t.Fatalf("parsePort(443) = (%d, %v), want (443, nil)", port, err)
	}

	if _, err := parsePort("not-a-port"); !errors.Is(err, strconv.ErrSyntax) {
		t.Fatalf("parsePort(invalid) error = %v, want wrapped syntax error", err)
	}
	if _, err := parsePort("70000"); err == nil {
		t.Fatal("parsePort(out of range) succeeded, want error")
	}
}

func TestRoundTripFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notes.txt")
	got, err := roundTripFile(path, "hello")
	if err != nil {
		t.Fatal(err)
	}
	if got != "hello" {
		t.Fatalf("roundTripFile() = %q, want hello", got)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("file was not written: %v", err)
	}
}

func TestFunctionValuesAndControlFlow(t *testing.T) {
	if got := apply(4, makeAdder(3)); got != 7 {
		t.Fatalf("apply() = %d, want 7", got)
	}
	if got := classifyScore(72); got != "pass" {
		t.Fatalf("classifyScore() = %q, want pass", got)
	}
	if got := sumThrough(4); got != 10 {
		t.Fatalf("sumThrough() = %d, want 10", got)
	}
}

func TestNamedValuesAndPointerMutation(t *testing.T) {
	value := 1
	increment(&value)
	if value != 2 {
		t.Fatalf("pointer update = %d, want 2", value)
	}
	if got := fahrenheit(20); got != 68 {
		t.Fatalf("fahrenheit(20) = %v, want 68", got)
	}
	if byteLength("Go界") != 5 || runeLength("Go界") != 3 {
		t.Fatal("string byte and rune lengths were not distinguished")
	}
}
