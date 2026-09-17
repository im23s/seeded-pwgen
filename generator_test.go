package main

import "testing"

func TestGenerateDeterministic(t *testing.T) {
	first, err := Generate(20, 3, "all")
	if err != nil {
		t.Fatalf("first generate: %v", err)
	}
	second, err := Generate(20, 3, "all")
	if err != nil {
		t.Fatalf("second generate: %v", err)
	}
	if first != second {
		t.Fatalf("not deterministic: %q != %q", first, second)
	}
}
