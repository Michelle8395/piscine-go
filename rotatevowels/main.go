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

func rotateVowels(s string) string {
	runes := []rune(s)
	var vowels []int
	for i, r := range runes {
		if isVowel(r) {
			vowels = append(vowels, i)
		}
	}
	if len(vowels) < 2 {
		return s
	}
	last := runes[vowels[len(vowels)-1]]
	for i := len(vowels) - 1; i > 0; i-- {
		runes[vowels[i]] = runes[vowels[i-1]]
	}
	runes[vowels[0]] = last
	return string(runes)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		z01.PrintRune('\n')
		return
	}

	for i, arg := range args {
		res := rotateVowels(arg)
		for _, r := range res {
			z01.PrintRune(r)
		}
		if i != len(args)-1 {
			z01.PrintRune(' ')
		}
	}
	z01.PrintRune('\n')
}
