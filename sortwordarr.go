package piscine

func SortWordArr(a []string) {
	n := len(a)
	if n < 2 {
		return
	}

	for i := 0; i < n-1; i++ {
		for j := i + 1; j < n; j++ {
			if a[j] < a[i] { 
				a[i], a[j] = a[j], a[i]
			}
		}
	}
}
