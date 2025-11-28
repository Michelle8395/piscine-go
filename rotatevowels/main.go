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

	if len(args) < 1 {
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

	if len(vowels) == 0 {
		for i, arg := range args {
			if i > 0 {
				z01.PrintRune(' ')
			}
			for _, r := range arg {
				z01.PrintRune(r)
			}
		}
		z01.PrintRune('\n')
		return
	}

	for i := len(vowels)/2 - 1; i >= 0; i-- {
		opp := len(vowels) - 1 - i
		vowels[i], vowels[opp] = vowels[opp], vowels[i]
	}

	vowelIndex := 0
	for argIndex, arg := range args {
		if argIndex > 0 {
			z01.PrintRune(' ')
		}
		for _, r := range arg {
			if isVowel(r) {
				z01.PrintRune(vowels[vowelIndex])
				vowelIndex++
			} else {
				z01.PrintRune(r)
			}
		}
	}
	z01.PrintRune('\n')
}
