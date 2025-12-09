package piscine

func ListSize(l *List) int {
	count := 0
	tmp := l.Head

	for tmp != nil {
		count++
		tmp = tmp.Next
	}
	return count
}
