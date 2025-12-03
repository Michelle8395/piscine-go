package piscine

func StringToIntSlice(str string) []int {
	if str == "" {
		return nil
	}

	res := make([]int, len(str))
	for i, c := range str {
		res[i] = int(c)
	}
	return res
}
