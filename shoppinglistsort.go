package piscine

func ShoppingListSort(slice []string) []string {
	result := slice

	n := len(result)

	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			if len(result[j]) < len(result[i]) {
				result[i], result[j] = result[j], result[i]
			}
		}
	}

	return result
}
