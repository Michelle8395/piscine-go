package piscine

func Unmatch(a []int) int {
	counts := make(map[int]int)

	for _, n := range a {
		counts[n]++
	}

	for num, c := range counts {
		if c%2 == 1 {
			return num
		}
	}

	return -1
}
