package piscine

import "github.com/01-edu/z01."

func PrintNbrBase(nbr int, base string) {
	if len(base) < 2 {
        z01.PrintRune('N')
        z01.PrintRune('V')
        return
    }

    seen := make(map[rune]bool)
    for _, ch := range base {
        if ch == '+'  ch == '-'  seen[ch] {
            z01.PrintRune('N')
            z01.PrintRune('V')
            return
        }
        seen[ch] = true
    }

    if nbr == 0 {
        z01.PrintRune(rune(base[0]))
        return
    }

    negative := nbr < 0
    if negative {
        z01.PrintRune('-')
    }

    var u uint64
    if !negative {
        u = uint64(nbr)
    } else if nbr != -9223372036854775808 {
        u = uint64(-nbr)
    } else {
        u = 9223372036854775808
    }

    baseLen := uint64(len(base))
    digits := []rune{}
    for u > 0 {
        digits = append(digits, rune(base[u%baseLen]))
        u /= baseLen
    }

    for i := len(digits) - 1; i >= 0; i-- {
        z01.PrintRune(digits[i])
    }

}