package main

import (
	"os"

	"github.com/01-edu/z01"
)

func isVowel(r rune) bool {
	switch r {
	case 'a', 'e', 'i', 'o', 'u',
		'A', 'E', 'I', 'O', 'U':
		return true
	}
	return false
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		z01.PrintRune('\n')
		return
	}

	var vowels []rune
	for _, arg := range args {
		for _, r := range arg {
			if isVowel(r) {
				vowels = append(vowels, r)
			}
		}
	}

	if len(vowels) > 1 {

		last := vowels[len(vowels)-1]
		for i := len(vowels) - 1; i > 0; i-- {
			vowels[i] = vowels[i-1]
		}
		vowels[0] = last
	}

	vowelIndex := 0
	for i, arg := range args {
		for _, r := range arg {
			if isVowel(r) && len(vowels) > 0 {
				z01.PrintRune(vowels[vowelIndex])
				vowelIndex++
			} else {
				z01.PrintRune(r)
			}
		}
		if i != len(args)-1 {
			z01.PrintRune(' ')
		}
	}
	z01.PrintRune('\n')
}
