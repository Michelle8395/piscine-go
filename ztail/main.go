package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 4 {
		os.Exit(1)
	}
	if os.Args[1] != "-c" {
		os.Exit(1)
	}

	var n int
	_, err := fmt.Sscanf(os.Args[2], "%d", &n)
	if err != nil || n < 0 {
		os.Exit(1)
	}

	files := os.Args[3:]
	multi := len(files) > 1
	hadError := false

	for i, name := range files {
		data, err := os.ReadFile(name)
		if err != nil {
			fmt.Printf("%v\n", err)
			hadError = true
			continue
		}

		if multi && i > 0 {
			fmt.Printf("\n")
		}

		if multi {
			fmt.Printf("==> %s <==\n", name)
		}

		if n > len(data) {
			fmt.Print(string(data))
		} else {
			fmt.Print(string(data[len(data)-n:]))
		}
	}

	if hadError {
		os.Exit(1)
	}
}
