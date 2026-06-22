package main

import (
	"fmt"
)

func main() {
	// Figure out how to make a trick strategy function
	// Make random player
	//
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
	playerRandom := Player{hand: hand, passStrat: passRandom}
	playerRandom = playerRandom
	fmt.Println(cardQS)
}
