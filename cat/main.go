package main

import (
	"io"
	"os"
)

func printFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = io.Copy(os.Stdout, f)
	return err
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		_, err := io.Copy(os.Stdout, os.Stdin)
		if err != nil {
			os.Stderr.Write([]byte(err.Error() + "\n"))
			os.Exit(1)
		}
		return
	}

	for _, path := range args {
		err := printFile(path)
		if err != nil {
			os.Stderr.Write([]byte("ERROR: " + err.Error() + "\n"))
			os.Exit(1)
		}
	}
}
