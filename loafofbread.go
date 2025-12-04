package piscine

func LoafOfBread(str string) string {
	runes := []rune(str)

	onlySpaces := true
	for _, r := range runes {
		if r != ' ' {
			onlySpaces = false
			break
		}
	}
	if len(runes) == 0 || onlySpaces {
		return "\n"
	}

	nonSpace := 0
	for _, r := range runes {
		if r != ' ' {
			nonSpace++
		}
	}

	if nonSpace < 5 {
		return "Invalid Output\n"
	}

	result := ""
	i := 0
	n := len(runes)

	for i < n {

		word := ""
		count := 0

		for i < n && count < 5 {
			if runes[i] != ' ' {
				word += string(runes[i])
				count++
			}
			i++
		}

		if word != "" {
			result += word + " "
		}

		if i < n {
			i++
		}
	}

	if len(result) > 0 && result[len(result)-1] == ' ' {
		result = result[:len(result)-1]
	}

	return result + "\n"
}
