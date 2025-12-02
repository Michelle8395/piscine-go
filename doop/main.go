package main

import (
	"os"
)

func main() {
	if len(os.Args) != 4 {
		return
	}

	aStr := os.Args[1]
	op := os.Args[2]
	bStr := os.Args[3]

	a, ok1 := atoi(aStr)
	b, ok2 := atoi(bStr)

	if !ok1 || !ok2 {
		return
	}

	switch op {
	case "+":
		res, ok := add(a, b)
		if ok {
			putnbr(res)
			putchar('\n')
		}
	case "-":
		res, ok := sub(a, b)
		if ok {
			putnbr(res)
			putchar('\n')
		}
	case "*":
		res, ok := mul(a, b)
		if ok {
			putnbr(res)
			putchar('\n')
		}
	case "/":
		if b == 0 {
			puts("No division by 0\n")
			return
		}
		putnbr(a / b)
		putchar('\n')
	case "%":
		if b == 0 {
			puts("No modulo by 0\n")
			return
		}
		putnbr(a % b)
		putchar('\n')
	default:
		return
	}
}

func putchar(c byte) {
	os.Stdout.Write([]byte{c})
}

func puts(s string) {
	os.Stdout.Write([]byte(s))
}

func putnbr(n int64) {
	if n < 0 {
		putchar('-')
		n = -n
	}
	if n >= 10 {
		putnbr(n / 10)
	}
	putchar(byte(n%10 + '0'))
}

func atoi(s string) (int64, bool) {
	if len(s) == 0 {
		return 0, false
	}

	sign := int64(1)
	i := 0
	var result int64 = 0

	if s[0] == '-' {
		sign = -1
		i++
	} else if s[0] == '+' {
		i++
	}

	for ; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
		digit := int64(s[i] - '0')

		if result > (9223372036854775807-digit)/10 {
			return 0, false
		}

		result = result*10 + digit
	}

	return result * sign, true
}

func add(a, b int64) (int64, bool) {
	res := a + b

	if (a > 0 && b > 0 && res < 0) ||
		(a < 0 && b < 0 && res > 0) {
		return 0, false
	}
	return res, true
}

func sub(a, b int64) (int64, bool) {
	res := a - b

	if (a > 0 && b < 0 && res < 0) ||
		(a < 0 && b > 0 && res > 0) {
		return 0, false
	}
	return res, true
}

func mul(a, b int64) (int64, bool) {
	if a == 0 || b == 0 {
		return 0, true
	}
	res := a * b

	if res/b != a {
		return 0, false
	}
	return res, true
}
