package main

import (
	"math/rand/v2"
	"slices"
)

// Main simulation
//
// Should be independant from CLI/UI
// CLI Creates players
//
// --0. Create/init players--
// 1. Create a deck
// 2. Shuffle/deal deck to players
// 3. Pick the pass direction
// 4. Call each player's pass functions + redistribute
// 5. Pick player with 2C
// 6. Go in order, calling logic function
// 7. Update current trick every time a player plays
// 8. At the end of the trick, update the game state
// 9. Keep track of score

func DealPlayers(players [4]*Player) {
	deck := make([]Card, 52)
	i := 0
	for suit := 0; suit <= 3; suit++ {
		for value := 2; value <= 14; value++ {
			deck[i] = Card{Suit: Suit{Num: suit}, Value: Value{Num: value}}
			i++
		}
	}

	rand.Shuffle(52,
		func(i, j int) {
			deck[i], deck[j] = deck[j], deck[i]
		})

	for i := 0; i <= 3; i++ {
		players[i].Hand = deck[i*13 : (i+1)*13]
	}
}

func HandlePassing(players [4]*Player, direction int) {
	passedCards := [4][3]Card{}
	for i, player := range players {
		playerPass := player.PassStrat(player.Hand)
		player.Hand = slices.DeleteFunc(player.Hand, func(card Card) bool { return card.IsIn(playerPass[:]) })
		passedCards[i] = playerPass
	}
	// TODO/left off: Assign the passed cards to the correct player based on direction
	// TODO/left off: Assign the passed cards to the correct player based on direction
	// TODO/left off: Assign the passed cards to the correct player based on direction
	// TODO/left off: Assign the passed cards to the correct player based on direction
	// TODO/left off: Assign the passed cards to the correct player based on direction
	// TODO/left off: Assign the passed cards to the correct player based on direction
	// TODO/left off: Assign the passed cards to the correct player based on direction
	// TODO/left off: Assign the passed cards to the correct player based on direction
	// TODO/left off: Assign the passed cards to the correct player based on direction
}
