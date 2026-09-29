package main

import (
	"errors"
	"math/rand"
	"strings"
)

const (
	minLength = 1
	maxLength = 4096
)

var charsetByName = map[string]string{
	"lower":   "abcdefghijklmnopqrstuvwxyz",
	"upper":   "ABCDEFGHIJKLMNOPQRSTUVWXYZ",
	"digits":  "0123456789",
	"symbols": "!@#$%^&*()-_=+[]{};:,.?",
	"alnum":   "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789",
	"all":     "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*()-_=+[]{};:,.?",
}

func resolveCharset(name string) (string, error) {
	chars, ok := charsetByName[name]
	if !ok {
		return "", errors.New("unknown charset: " + name)
	}
	return chars, nil
}

func Generate(length int, seed int64, charsetName string) (string, error) {
	if length < minLength || length > maxLength {
		return "", errors.New("length must be between 1 and 4096")
	}

	chars, err := resolveCharset(charsetName)
	if err != nil {
		return "", err
	}

	rng := rand.New(rand.NewSource(seed))
	var out strings.Builder
	out.Grow(length)
	for i := 0; i < length; i++ {
		out.WriteByte(chars[rng.Intn(len(chars))])
	}
	return out.String(), nil
}
