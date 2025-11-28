package piscine

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	prog := os.Args[0]

	for _, r := range prog {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}
