package piscine

import "fmt"

func DealAPackOfCards(deck []int) {
	player := 1

	for i := 0; i < len(deck); i += 3 {
		fmt.Printf("Player %d: %d, %d, %d\n",
			player,
			deck[i], deck[i+1], deck[i+2],
		)
		player++
	}
}
