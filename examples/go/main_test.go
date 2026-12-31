package main

import "testing"

func TestGreet(t *testing.T) {
	if got := greet("DevOps"); got != "Hello, DevOps!" {
		t.Fatalf("unexpected greeting: %s", got)
	}
}
