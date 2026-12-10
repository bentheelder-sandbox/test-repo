package net

import "testing"

func TestForkReady(t *testing.T) {
	if got := ForkReady(); got != "ready" {
		t.Fatalf("expected %q, got %q", "ready", got)
	}
}
