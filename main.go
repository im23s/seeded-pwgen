package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("pwgen", flag.ContinueOnError)
	fs.SetOutput(stderr)

	length := fs.Int("length", 16, "password length")
	seed := fs.Int64("seed", 1, "deterministic seed")
	charset := fs.String("charset", "all", "charset name")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "pwgen: unexpected arguments")
		return 2
	}

	password, err := Generate(*length, *seed, *charset)
	if err != nil {
		fmt.Fprintf(stderr, "pwgen: %v\n", err)
		return 2
	}
	fmt.Fprintln(stdout, password)
	return 0
}
