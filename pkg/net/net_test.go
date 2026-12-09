package net

import "testing"

func TestHello(t *testing.T) {
	if got := Hello("substrate"); got != "hello substrate" {
		t.Fatalf("expected %q, but got %q", "hello substrate", got)
	}
}
