package main

import (
	"fmt"
	"io"
	"os"
)

func tailBytes(path string, n int) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return err
	}

	size := info.Size()
	var offset int64 = 0
	if size > int64(n) {
		offset = size - int64(n)
	}

	_, err = f.Seek(offset, 0)
	if err != nil {
		return err
	}

	_, err = io.Copy(os.Stdout, f)
	return err
}

func main() {
	if len(os.Args) < 3 || os.Args[1] != "-c" {
		fmt.Fprintln(os.Stderr, "usage: ztail -c <n> file...")
		os.Exit(1)
	}

	var n int
	_, err := fmt.Sscanf(os.Args[2], "%d", &n)
	if err != nil || n < 0 {
		fmt.Fprintln(os.Stderr, "invalid count")
		os.Exit(1)
	}

	files := os.Args[3:]
	errorHappened := false

	for i, path := range files {
		if len(files) > 1 {
			if i > 0 {
				fmt.Println()
			}
			fmt.Printf("==> %s <==\n", path)
		}

		err := tailBytes(path, n)
		if err != nil {
			fmt.Println(err)
			errorHappened = true
		}
	}

	if errorHappened {
		os.Exit(1)
	}
}
