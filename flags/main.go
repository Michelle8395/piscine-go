package main

import (
	"os"

	"github.com/01-edu/z01"
)

func printHelp() {
	helpText := []string{
		"--insert",
		"  -i",
		"\t This flag inserts the string into the string passed as argument.",
		"--order",
		"  -o",
		"\t This flag will behave like a boolean, if it is called it will order the argument.",
	}

	for _, line := range helpText {
		for _, r := range line {
			z01.PrintRune(r)
		}
		z01.PrintRune('\n')
	}
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		printHelp()
		return
	}

	insertVal := ""
	doOrder := false
	mainStr := ""

	for _, a := range args {
		switch {
		case len(a) >= 9 && a[:9] == "--insert=":
			insertVal = a[9:]
		case len(a) >= 3 && a[:3] == "-i=":
			insertVal = a[3:]
		case a == "--order" || a == "-o":
			doOrder = true
		default:
			if mainStr == "" {
				mainStr = a
			}
		}
	}

	mainStr += insertVal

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
