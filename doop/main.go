package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 4 {
		return
	}

	aStr := os.Args[1]
	op := os.Args[2]
	bStr := os.Args[3]

	a, err1 := strconv.ParseInt(aStr, 10, 64)
	b, err2 := strconv.ParseInt(bStr, 10, 64)

	if err1 != nil || err2 != nil {
		return
	}

	switch op {
	case "+":
		res, ok := add(a, b)
		if ok {
			fmt.Println(res)
		}
	case "-":
		res, ok := sub(a, b)
		if ok {
			fmt.Println(res)
		}
	case "*":
		res, ok := mul(a, b)
		if ok {
			fmt.Println(res)
		}
	case "/":
		if b == 0 {
			fmt.Println("No division by 0")
			return
		}
		res := a / b
		fmt.Println(res)
	case "%":
		if b == 0 {
			fmt.Println("No modulo by 0")
			return
		}
		res := a % b
		fmt.Println(res)
	default:
		return
	}
}

func add(a, b int64) (int64, bool) {
	res := a + b
	if (a > 0 && b > 0 && res < 0) || (a < 0 && b < 0 && res > 0) {
		return 0, false
	}
	return res, true
}

func sub(a, b int64) (int64, bool) {
	res := a - b
	if (a > 0 && b < 0 && res < 0) || (a < 0 && b > 0 && res > 0) {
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
