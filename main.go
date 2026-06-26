package main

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
	Players      [4]Player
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
	p1 := Player{Hand: hand, PassStrat: passRandom, TrickStrat: trickRandom, Name: "P1"}
	p2 := Player{Hand: hand, PassStrat: passRandom, TrickStrat: trickRandom, Name: "P1"}
	p3 := Player{Hand: hand, PassStrat: passRandom, TrickStrat: trickRandom, Name: "P1"}

	// name := getInput("Enter your name.")

	user := Player{Hand: hand, PassStrat: passUI, TrickStrat: trickUI, Name: "YOU"}
	// trick := TrickState{
	// 	Suit{Name: "S"},
	// 	user,
	// 	map[string]Card{
	// 		"P1":  NewCard("AS"),
	// 		"YOU": NewCard("10S"),
	// 	},
	// 	"",
	// 	0,
	// }
	// game := PlayerViewGameState{
	// 	trick,
	// 	[]TrickState{},
	// 	[4]Player{p1, p2, p3, user},
	// 	false,
	// 	false,
	// }
	// user.PassStrat(user.Hand)
	// fmt.Println(user.Hand)
	// user.TrickStrat(user, trick, game)
	players := [4]*Player{&p1, &p2, &p3, &user}
	DealPlayers(players)
	direction := PassDirection{1, 2, 3, 0} // Clockwise/Right
	HandlePassing(players, direction)
	user.TrickStrat(user, TrickState{}, PlayerViewGameState{})
	PlayTrick(players, 2)
}
