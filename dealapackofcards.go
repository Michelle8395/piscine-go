package piscine

import "fmt"

func DealAPackOfCards(deck []int) {
	player := 1
	i := 0

	for {
		if i+2 >= cap(deck) || i+2 >= 12 {
			break
		}
		fmt.Printf("Player %d: %d, %d, %d\n",
			player,
			deck[i], deck[i+1], deck[i+2],
		)
		player++
		i += 3
	}
}
