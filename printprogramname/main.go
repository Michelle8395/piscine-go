package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	prog := os.Args[0]

	lastSlash := -1
	for i, r := range prog {
		if r == '/' {
			lastSlash = i
		}
	}

	start := 0
	if lastSlash != -1 {
		start = lastSlash + 1
	}

	for _, r := range prog[start:] {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}
