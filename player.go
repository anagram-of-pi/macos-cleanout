package main

import (
	"bufio"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Player struct {
	Hand       Hand
	PassStrat  func(Hand) [3]Card
	TrickStrat func(Player, TrickState, PlayerViewGameState) Card
	Name       string
	Points     int
}

func (player *Player) PassCards(hand Hand) [3]Card {
	passedCards := player.PassStrat(hand)

	// Remove passed cards from player hand
	player.Hand = slices.DeleteFunc(
		player.Hand,
		func(c Card) bool {
			return slices.Contains(passedCards[:], c)
		},
	)

	return passedCards
}

func (player *Player) TakeCards(cards []Card) {
	// Combine player.hand and cards
	player.Hand = append(player.Hand, cards...)
}

// If start of game (current trick num 0, cards played is nil) then only return 2C
// If player has any of lead suit, remove all of the non-suits
// If first trick, remove all hearts + QS
// If no cards have been played and hearts have not been broken and QS not been played, then remove all hearts
func (player *Player) GetValidMoves(currentTrick TrickState, gameState PlayerViewGameState) []Card {
	checkSuitInHand := func(hand Hand, suit Suit) bool {
		for _, card := range hand {
			if card.Suit.ToNum() == suit.ToNum() {
				return true
			}
		}
		return false
	}
	checkCardInHand := func(hand Hand, cardToCheck Card) bool {
		for _, card := range hand {
			if card.Suit.ToNum() == cardToCheck.Suit.ToNum() &&
				card.Value.ToNum() == cardToCheck.Value.ToNum() {

				return true
			}
		}
		return false
	}
	getCardsOfSuit := func(hand Hand, suit Suit) []Card {
		suitedCards := []Card{}
		for _, card := range hand {
			if card.Suit.ToNum() == suit.ToNum() {
				suitedCards = append(suitedCards, card)
			}
		}
		return suitedCards
	}
	isStartOfTrick := currentTrick.CardsPlayed == nil || currentTrick.LeadSuit == Suit{}
	isFirstTrick := currentTrick.Number == 0
	isStartOfGame := isFirstTrick && isStartOfTrick
	hasLeadSuit := isStartOfTrick || checkSuitInHand(player.Hand, currentTrick.LeadSuit)
	heartsCannotLead := isStartOfTrick && !gameState.HeartsBroken && !gameState.QSPlayed

	validCards := []Card{}

	// Start with 2C
	if isStartOfGame {
		if checkCardInHand(player.Hand, NewCard("2C")) {
			return []Card{NewCard("2C")}
		} else {
			return []Card{}
		}
	}

	if isStartOfTrick {
		// (Mostly) all cards are allowed to start
		validCards = append(validCards, player.Hand...)
	} else if hasLeadSuit {
		// If we are following and have some of lead suit, only that is allowed
		validCards = append(validCards, getCardsOfSuit(player.Hand, currentTrick.LeadSuit)...)
	}

	if heartsCannotLead {
		validCards = slices.DeleteFunc(validCards, func(card Card) bool {
			return card.Suit.ToNum() <= 2 // Hearts
		})
	}

	// Hearts and QS are not allowed on first trick
	if isFirstTrick {
		// Remove all hearts and QS
		validCards = slices.DeleteFunc(validCards, func(card Card) bool {
			if card.Suit.ToNum() == 2 { // Hearts
				return true
			}
			if card.Equals(NewCard("QS")) { // QS
				return true
			}
			return false
		})
	}

	return validCards
}

// --- Strats ---

func passRandom(hand Hand) [3]Card {
	order := rand.Perm(len(hand))

	passedCards := [3]Card{
		hand[order[0]],
		hand[order[1]],
		hand[order[2]],
	}

	return passedCards
}

func trickRandom(player Player, currentTrick TrickState, gameState PlayerViewGameState) Card {
	validCards := player.GetValidMoves(currentTrick, gameState)
	return validCards[rand.IntN(len(validCards))]
}

func getInput(text string) string {
	// Create a scanner tied to standard input
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Printf("%v\n\t>> ", text)

	// Trigger the scanner to read a line
	if scanner.Scan() {
		return scanner.Text()
	}

	return ""
}

func passUI(hand Hand) [3]Card {
	hand = slices.Clone(hand)
	passedCards := [3]Card{}

	for passIdx := 0; passIdx <= 2; passIdx++ {
		fmt.Printf("\nPASSING CARD #%v\nHAND:\n", passIdx+1)

		printCards(hand, hand)

		cardIndex := -1
		for cardIndex == -1 {
			var err error
			cardIndex, err = strconv.Atoi(getInput(fmt.Sprintf("Choose a card to pass (01-%02d)", len(hand))))
			if err != nil || cardIndex < 1 || cardIndex > len(hand) {
				cardIndex = -1
			}
		}
		passedCards[passIdx] = hand[cardIndex-1]
		hand = slices.Delete(hand, cardIndex-1, cardIndex)
	}

	return passedCards
}

func trickUI(player Player, currentTrick TrickState, gameState PlayerViewGameState) Card {
	validCards := player.GetValidMoves(currentTrick, gameState)

	fmt.Printf("\nTRICK #%02d\n", currentTrick.Number+1)
	lineLengths := make([]int, 0, len(gameState.Players))
	for _, player := range gameState.Players {
		// PlayerName: 10S
		len := len(player.Name)
		lineLengths = append(lineLengths, len)
	}
	maxLength := slices.Max(lineLengths)
	for _, player := range gameState.Players {
		name := player.Name
		card, ok := currentTrick.CardsPlayed[name]
		cardString := "  -"
		spacer := strings.Repeat(" ", maxLength-len(name))
		if ok {
			cardString = card.String()
			if len(cardString) == 2 {
				cardString = " " + cardString
			}
		}
		text := fmt.Sprint(name, ": ", spacer, cardString)
		fmt.Println(text)
	}

	fmt.Println("\nHAND:")
	printCards(player.Hand, validCards)
	cardIndex := -1
	for cardIndex == -1 {
		var err error
		cardIndex, err = strconv.Atoi(getInput(fmt.Sprintf("Play a card (01-%02d)", len(validCards))))
		// TODO: REMOVE THIS!!!
		// cardIndex == 1 bypass is TEMPORARY
		if cardIndex == 1 {
			return NewCard("2C")
		}
		if err != nil || cardIndex < 1 || cardIndex > len(validCards) {
			cardIndex = -1
		}
	}

	return validCards[cardIndex-1]
}

func printCards(cards []Card, validCards []Card) {
	values := make([]string, 0, 13)
	i := 0
	for _, card := range cards {
		cardString := card.String()
		if len(cardString) == 2 {
			cardString = " " + cardString
		}
		if card.IsIn(validCards) {
			i++
			values = append(values, fmt.Sprintf("[%02d] %v", i, cardString))
		} else {
			values = append(values, fmt.Sprintf("[  ] %v", cardString))
		}
	}

	for i, v := range values {
		fmt.Print(v)
		if math.Mod(float64(i), 4) == 3 {
			fmt.Println()
		} else {
			fmt.Print("  |  ")
		}
	}
	println()
}

/*
 * Trick #01:
 * P1:2C | P2:AC | P3:10C | YOU:JC
 * --------
 * Trick #02:
 * P1:     -
 * P2:   10S
 * P3:    6S
 * YOU:    -
 * --------
 * Hand:
 * [01] AS  |  [--] 6H  |  [--] 6D  |  [--] 5D
 * [--] 9H  |  [--] JH  |  [02] KS  |  [--] 7H
 * [--] 8D  |  [03] 4S  |           |
 *          |           |           |
 *
 * Play a card (01-03)
 *     >>
 */

/*
 * PASSING LEFT
 * Hand:
 * [01] AS  |  [02] 6H  |  [03] 6D  |  [04] 5D
 * [05] 9H  |  [06] JH  |  [07] KS  |  [08] 7H
 * [09] 8D  |  [10] 4S  |  [11] 7C  |  [12] 7C
 * [13] 3C  |           |           |
 *
 * Pass a card (01-13)
 *     >>
 */
