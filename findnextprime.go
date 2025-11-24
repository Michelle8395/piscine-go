package piscine

func FindNextPrime(nb int) int {
	if nb <= 2 {
		return 2
	}
	if nb%2 == 0 {
		nb++
	}

	for {
		prime := 1
		i := 3
		for i*i <= nb {
			if nb%i == 0 {
				prime = 0
				break
			}
			i += 2
		}
		if prime == 1 {
			return nb
		}
		nb += 2
	}
}
