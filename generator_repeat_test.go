package main

import "testing"

func TestGenerateRepeatabilityTable(t *testing.T) {
	tests := []struct {
		name    string
		length  int
		seed    int64
		charset string
	}{
		{name: "default all", length: 20, seed: 3, charset: "all"},
		{name: "digits", length: 16, seed: 9, charset: "digits"},
		{name: "symbols", length: 10, seed: 5, charset: "symbols"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			first, err := Generate(tc.length, tc.seed, tc.charset)
			if err != nil {
				t.Fatalf("first: %v", err)
			}
			second, err := Generate(tc.length, tc.seed, tc.charset)
			if err != nil {
				t.Fatalf("second: %v", err)
			}
			if first != second {
				t.Fatalf("mismatch: %q != %q", first, second)
			}
		})
	}
}
