package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

// Main simulation
//
// Should be independant from CLI/UI
// CLI Creates players
//
// -- 0. Create/init players--
// - 1. Create a deck
// - 2. Shuffle/deal deck to players
// -- 3. Pick the pass direction--
// - 4. Call each player's pass functions + redistribute
// - 5. Pick player with 2C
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

type PassDirection struct {
	p0 int
	p1 int
	p2 int
	p3 int
}

// Direction is a PassDirection that maps a player to where its cards go,
// e.g. mod(x+1, 4) for right, mod(x-1, 4) for left
func HandlePassing(players [4]*Player, direction PassDirection) {
	passedCards := [4][3]Card{}
	for i, player := range players {
		playerPass := player.PassStrat(player.Hand)
		fmt.Println(player.Hand)
		fmt.Println(player.Hand[0].Value)
		player.Hand = slices.DeleteFunc(player.Hand, func(card Card) bool {
			fmt.Println("Deleting", card, ": ", card.IsIn(playerPass[:]))
			return card.IsIn(playerPass[:])
		})
		passedCards[i] = playerPass
	}
	players[direction.p0].Hand = append(players[direction.p0].Hand, passedCards[0][:]...)
	players[direction.p1].Hand = append(players[direction.p1].Hand, passedCards[1][:]...)
	players[direction.p2].Hand = append(players[direction.p2].Hand, passedCards[2][:]...)
	players[direction.p3].Hand = append(players[direction.p3].Hand, passedCards[3][:]...)
}

func Get2CPlayer(players [4]*Player) int {
	card2C := NewCard("2C")
	for i, player := range players {
		if card2C.IsIn(player.Hand) {
			return i
		}
	}
	return -1
}

func PlayTrick(players [4]*Player, startPlayer int, gamestate PlayerViewGameState, trickNum int) {
	trick := TrickState{
		LeadPlayer: *players[startPlayer],
		Number:     trickNum,
	}
	gamestate.CurrentTrick = trick

	var cardsPlayed [4]Card

	for i, player := range players {
		i = (i + startPlayer) % 4
		playedCard := player.TrickStrat(*player, trick, gamestate)
		if trick.CardsPlayed == nil {
			trick.LeadSuit = playedCard.Suit
			trick.LeadPlayer = *player
		}
		trick.CardsPlayed[player.Name] = playedCard
		cardsPlayed[i] = playedCard
	}
}
