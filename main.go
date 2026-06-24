package main

import (
	"fmt"
)

type TrickState struct {
	LeadSuit    Suit
	LeadPlayer  Player
	CardsPlayed map[string]Card
	Winner      string
	Number      int
}

type PlayerViewGameState struct {
	CurrentTrick TrickState
	TrickHistory []TrickState
	HeartsBroken bool
	QSPlayed     bool
}

func main() {
	// Make architecture to play a game with bots
	// Make human player where stat funcs ask for input
	cardQS := Card{Value{Name: "Q"}, Suit{Name: "S"}}
	hand := Hand{
		Card{Value{Name: "6"}, Suit{Name: "H"}},
		Card{Value{Name: "6"}, Suit{Name: "S"}},
		Card{Value{Name: "8"}, Suit{Name: "S"}},
		Card{Value{Name: "6"}, Suit{Name: "C"}},
		Card{Value{Name: "J"}, Suit{Name: "C"}},
		Card{Value{Name: "J"}, Suit{Name: "S"}},
		Card{Value{Name: "9"}, Suit{Name: "S"}},
		Card{Value{Name: "9"}, Suit{Name: "H"}},
		Card{Value{Name: "J"}, Suit{Name: "H"}},
		Card{Value{Name: "K"}, Suit{Name: "S"}},
		Card{Value{Name: "7"}, Suit{Name: "H"}},
		Card{Value{Name: "2"}, Suit{Name: "D"}},
		Card{Value{Name: "2"}, Suit{Name: "H"}},
		cardQS,
	}
	playerRandom := Player{Hand: hand, PassStrat: passRandom, TrickStrat: trickRandom, Name: "P1"}
	fmt.Println(playerRandom.Hand)

	a := getInput("Enter your name.")
	fmt.Println(a)
}
