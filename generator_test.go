package main

import (
	"strings"
	"testing"
)

func TestGenerateDeterministic(t *testing.T) {
	tests := []struct {
		name    string
		length  int
		seed    int64
		charset string
	}{
		{name: "all", length: 20, seed: 3, charset: "all"},
		{name: "digits", length: 12, seed: 42, charset: "digits"},
		{name: "lower", length: 8, seed: 7, charset: "lower"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			first, err := Generate(tc.length, tc.seed, tc.charset)
			if err != nil {
				t.Fatalf("first generate: %v", err)
			}
			second, err := Generate(tc.length, tc.seed, tc.charset)
			if err != nil {
				t.Fatalf("second generate: %v", err)
			}
			if first != second {
				t.Fatalf("not deterministic: %q != %q", first, second)
			}
			if len(first) != tc.length {
				t.Fatalf("length = %d, want %d", len(first), tc.length)
			}
		})
	}
}

func TestGenerateUsesCharset(t *testing.T) {
	tests := []struct {
		name    string
		charset string
	}{
		{name: "lower", charset: "lower"},
		{name: "upper", charset: "upper"},
		{name: "digits", charset: "digits"},
		{name: "symbols", charset: "symbols"},
		{name: "alnum", charset: "alnum"},
		{name: "all", charset: "all"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			password, err := Generate(64, 11, tc.charset)
			if err != nil {
				t.Fatalf("generate: %v", err)
			}
			allowed, err := resolveCharset(tc.charset)
			if err != nil {
				t.Fatalf("resolve charset: %v", err)
			}
			for i := 0; i < len(password); i++ {
				if !strings.ContainsRune(allowed, rune(password[i])) {
					t.Fatalf("byte %q not in charset %q", password[i], tc.charset)
				}
			}
		})
	}
}

func TestGenerateRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name    string
		length  int
		charset string
	}{
		{name: "zero length", length: 0, charset: "all"},
		{name: "negative length", length: -1, charset: "all"},
		{name: "length too large", length: maxLength + 1, charset: "all"},
		{name: "unknown charset", length: 8, charset: "bogus"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Generate(tc.length, 1, tc.charset); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}
