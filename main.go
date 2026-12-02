package main

import (
	"fmt"
	"os"
)

func main() {
	entries, err := os.ReadDir(".")
	if err != nil {
		fmt.Fprintf(os.Stderr, "fs-explorer: %v\n", err)
		os.Exit(1)
	}
	for _, entry := range entries {
		fmt.Fprintln(os.Stdout, entry.Name())
	}
}
