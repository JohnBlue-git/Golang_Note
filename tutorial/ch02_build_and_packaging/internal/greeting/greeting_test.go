package greeting

import "testing"

func TestMessage(t *testing.T) {
	if got := Message("Go"); got != "Hello, Go" {
		t.Fatalf("Message() = %q, want %q", got, "Hello, Go")
	}
	if got := Message(" Ada "); got != "Hello, Ada" {
		t.Fatalf("Message() with whitespace = %q, want %q", got, "Hello, Ada")
	}
}
