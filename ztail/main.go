package main

import (
	"fmt"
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
	offset := int64(0)
	if size > int64(n) {
		offset = size - int64(n)
	}

	_, err = f.Seek(offset, 0)
	if err != nil {
		return err
	}

	buf := make([]byte, 4096)
	for {
		readCount, readErr := f.Read(buf)
		if readCount > 0 {
			os.Stdout.Write(buf[:readCount])
		}
		if readErr != nil {
			break
		}
	}

	return nil
}

func main() {
	args := os.Args

	if len(args) < 4 || args[1] != "-c" {
		fmt.Fprintln(os.Stderr, "usage: ztail -c <n> file...")
		os.Exit(1)
	}

	var n int
	_, err := fmt.Sscanf(args[2], "%d", &n)
	if err != nil || n < 0 {
		fmt.Fprintln(os.Stderr, "invalid count")
		os.Exit(1)
	}

	files := args[3:]
	errorHappened := false
	firstValidPrinted := false

	for _, path := range files {

		f, err := os.Open(path)
		if err != nil {
			fmt.Println(err)
			errorHappened = true
			continue
		}
		f.Close()

		if len(files) > 1 {

			if firstValidPrinted {
				fmt.Println()
			} else {
				fmt.Println()
			}
			fmt.Printf("==> %s <==\n", path)
			firstValidPrinted = true
		}

		err = tailBytes(path, n)
		if err != nil {
			fmt.Println(err)
			errorHappened = true
		}
	}

	if errorHappened {
		os.Exit(1)
	}
}
