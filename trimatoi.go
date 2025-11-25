package piscine

func TrimAtoi(s string) int {
	num := 0
	sign := 1
	started := false

	for _, r := range s {
		if !started && r == '-' {
			sign = -1
			started = true
			continue
		}
		if !started && r == '+' {
			started = true
			continue
		}
		if r >= '0' && r <= '9' {
			num = num*10 + int(r-'0')
			started = true
		}
	}

	return num * sign
}
