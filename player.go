package main

type Player struct {
	hand       Hand
	passStrat  func(Hand) [3]Card
	name       string
	trickStrat func()
}

func (player *Player) passCards(hand Hand) [3]Card {
	return player.passStrat(hand)
}
