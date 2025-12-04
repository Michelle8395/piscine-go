package piscine

func LoafOfBread(str string) string {
	result := ""
	count := 0
	word := ""

	nonSpace := 0
	for _, r := range str {
		if r != ' ' {
			nonSpace++
		}
	}
	if nonSpace < 5 {
		return "Invalid Output\n"
	}

	i := 0
	runes := []rune(str)

	for i < len(runes) {

		for count < 5 && i < len(runes) {
			if runes[i] != ' ' {
				word += string(runes[i])
				count++
			}
			i++
		}

		if count == 5 {
			result += word + " "
			word = ""
			count = 0

			for i < len(runes) {
				if runes[i] != ' ' {
					i++
					break
				}
				i++
			}
		}
	}

	if result != "" {
		result = result[:len(result)-1] + "\n"
	}

	return result
}
