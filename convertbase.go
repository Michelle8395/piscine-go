package piscine

func ConvertBase(nbr, baseFrom, baseTo string) string {
	decValue := toDecimal(nbr, baseFrom)
	return fromDecimal(decValue, baseTo)
}

func toDecimal(nbr, base string) int {
	baseLen := len(base)
	result := 0

	for _, r := range nbr {
		result = result*baseLen + indexOf(r, base)
	}

	return result
}

func fromDecimal(n int, base string) string {
	if n == 0 {
		return string(base[0])
	}

	baseLen := len(base)
	res := ""

	for n > 0 {
		res = string(base[n%baseLen]) + res
		n /= baseLen
	}

	return res
}

func indexOf(r rune, base string) int {
	for i, br := range base {
		if br == r {
			return i
		}
	}
	return -1
}
