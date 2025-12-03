package piscine

func ShoppingSummaryCounter(str string) map[string]int {
	result := make(map[string]int)
	word := ""

	for i := 0; i < len(str); i++ {
		c := str[i]
		if c == ' ' || c == '\t' || c == '\n' {
			if word != "" {
				result[word]++
				word = ""
			}
		} else {
			word += string(c)
		}
	}

	if word != "" {
		result[word]++
	}

	return result
}
