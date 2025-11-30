package main

import "github.com/01-edu/z01"

type point struct {
	x int
	y int
}

func putStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func putInt(n int) {
	if n < 0 {
		z01.PrintRune('-')
		n = -n
	}
	if n/('A'-'@') > 0 {
		putInt(n / ('A' - '@'))
	}
	z01.PrintRune('0' + rune(n%('A'-'@')))
}

func setPoint(ptr *point) {
	ten := int('A' - '@')
	four := int('E' - 'A')
	two := int('C' - 'A')
	ptr.x = four*ten + two
	ptr.y = two*ten + one()
}

func one() int {
	return int('B' - 'A')
}

func main() {
	points := &point{}

	setPoint(points)

	putStr("x = ")
	putInt(points.x)
	putStr(", y = ")
	putInt(points.y)
	z01.PrintRune('\n')
}
