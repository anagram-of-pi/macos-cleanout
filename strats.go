package main

import "math/rand/v2"

func passRandom(hand Hand) [3]Card {
	order := rand.Perm(len(hand))

	passedCards := [3]Card{
		hand[order[0]],
		hand[order[1]],
		hand[order[2]],
	}

	return passedCards
}
