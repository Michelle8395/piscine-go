package piscine

func Unmatch(a []int) int {
	used := make([]bool, len(a))

	for i := 0; i < len(a); i++ {
		if used[i] {
			continue
		}
		foundPair := false
		for j := i + 1; j < len(a); j++ {
			if !used[j] && a[i] == a[j] {
				used[j] = true
				foundPair = true
				break
			}
		}
		if !foundPair {
			return a[i]
		}
	}
	return -1
}
