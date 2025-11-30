package main

import (
	"github.com/01-edu/z01"
)

type point struct {
	x int
	y int
}

func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func printInt(n int) {
	if n < 0 {
		z01.PrintRune('-')
		n = -n
	}
	if n >= 10 {
		printInt(n / 10)
	}
	z01.PrintRune(rune('0' + n%10))
}

func make42() int {
	a := 'J' - 'A'
	b := a * a
	c := b / (a + 1)
	return b - c*(a+1) + (a + 1) + (a + 1)
}

func make21() int {
	return make42() / ('C' - 'A' + 1)
}

func setPoint(ptr *point) {
	ptr.x = make42()
	ptr.y = make21()
}

func main() {
	points := &point{}

	setPoint(points)

	printStr("x = ")
	printInt(points.x)
	printStr(", y = ")
	printInt(points.y)
	z01.PrintRune('\n')
}
