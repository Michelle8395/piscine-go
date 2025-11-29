package piscine

func ConcatParams(args []string) string {
	if len(args) == 0 {
		return ""
	}

	result := ""

	for i, v := range args {

		result = result + v

		if i < len(args)-1 {
			result = result + "\n"
		}
	}
	return result
}
