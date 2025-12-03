package piscine

func StringToIntSlice(str string) []int {
	result := make([]int, 0)

	for _, c := range str {
		result = append(result, int(c))
	}

	return result
}
