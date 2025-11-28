package main

import (
	"fmt"
	"os"

	"github.com/01-edu/z01"
)

func printHelp() {
	fmt.Println("--insert")
	fmt.Println("  -i")
	fmt.Println("\t This flag inserts the string into the string passed as argument.")
	fmt.Println("--order")
	fmt.Println("  -o")
	fmt.Println("\t This flag will behave like a boolean, if it is called it will order the argument.")
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 {
		printHelp()
		return
	}

	if args[0] == "--help" || args[0] == "-h" {
		printHelp()
		return
	}

	insertVal := ""
	doOrder := false
	var mainStr string

	for _, a := range args {
		if len(a) >= 9 && a[:9] == "--insert=" {
			insertVal = a[9:]
		} else if a == "-i" {
		} else if a == "--order" || a == "-o" {
			doOrder = true
		} else {
			if mainStr == "" {
				mainStr = a
			}
		}
	}

	if mainStr == "" {
		mainStr = ""
	}

	mainStr = mainStr + insertVal

	if doOrder {
		runes := []rune(mainStr)

		for i := 0; i < len(runes)-1; i++ {
			for j := 0; j < len(runes)-i-1; j++ {
				if runes[j] > runes[j+1] {
					runes[j], runes[j+1] = runes[j+1], runes[j]
				}
			}
		}

		mainStr = string(runes)
	}

	for _, r := range mainStr {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}
