package main

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

type Card struct {
	Value Value
	Suit  Suit
}

type Suit struct {
	Name string
	Num  int
}
type Value struct {
	Name string
	Num  int
}

type Hand []Card

func (card Card) String() string {
	value := card.Value.ToName()
	suit := card.Suit.ToName()
	return fmt.Sprint(value, suit)
}

func (suit *Suit) ToName() string {
	// If suit was initialized without a Num (just a Name)
	if suit.Num == 0 && suit.Name != "" {
		// Then give it a Num
		suit.ToNum()
	}

	suits := map[int]string{
		0: "C",
		1: "D",
		2: "H",
		3: "S",
	}
	name := suits[suit.Num]

	suit.Name = name
	return name
}
func (value *Value) ToName() string {
	// If value was initialized without a Num (just a Name)
	if value.Num == 0 && value.Name != "" {
		// Then give it a Num
		value.ToNum()
	}

	values := map[int]string{
		11: "J",
		12: "Q",
		13: "K",
		14: "A",
	}
	name := ""
	if value.Num < 2 {
		name = ""
	} else if value.Num <= 10 {
		name = strconv.Itoa(value.Num)
	} else if value.Num <= 14 {
		name = values[value.Num]
	}

	value.Name = name
	return name
}
func (suit *Suit) ToNum() int {
	// If suit was initialized without a Name (just a Num)
	if suit.Name == "" && suit.Num != 0 {
		// Then give it a Name
		suit.ToName()
	}

	suits := map[string]int{
		"C": 0,
		"D": 1,
		"H": 2,
		"S": 3,
	}
	var num int
	// Check if suit.Name is an invalid suit string (not in [C, D, H, S])
	if !slices.Contains(slices.Collect(maps.Keys(suits)), suit.Name) {
		num = 0
	} else {
		num = suits[suit.Name]
	}

	suit.Num = num
	return num
}
func (value *Value) ToNum() int {
	if value.Num >= 2 && value.Num <= 14 {
		return value.Num
	}

	values := map[string]int{
		"2":  2,
		"3":  3,
		"4":  4,
		"5":  5,
		"6":  6,
		"7":  7,
		"8":  8,
		"9":  9,
		"10": 10,
		"J":  11,
		"Q":  12,
		"K":  13,
		"A":  14,
	}

	var num int
	// Check if name is an invalid value string (not in [2 ... 10, J, Q, K, A])
	if !slices.Contains(slices.Collect(maps.Keys(values)), value.Name) {
		num = 0
	} else {
		num = values[value.Name]
	}

	value.Num = num
	return num
}

func (card1 *Card) Equals(card2 Card) bool {
	if card1.Value.ToNum() != card2.Value.ToNum() {
		return false
	}
	if card1.Suit.ToNum() != card2.Suit.ToNum() {
		return false
	}
	return true
}

func (card *Card) IsIn(list []Card) bool {
	for _, c := range list {
		if card.Equals(c) {
			return true
		}
	}
	return false
}

func NewCard(name string) Card {
	if len(name) != 2 {
		if len(name) == 3 && name[:2] == "10" {
			// Quick fix for 10 being longer (e.g. 8S, 9S, 10S, JS)
			valueName := "10"
			suitName := string([]byte{name[2]})

			return Card{Value: Value{Name: valueName}, Suit: Suit{Name: suitName}}
		}
		return Card{}
	}

	valueName := string([]byte{name[0]})
	suitName := string([]byte{name[1]})

	return Card{Value: Value{Name: valueName}, Suit: Suit{Name: suitName}}
}

func (hand Hand) String() string {
	cardStrings := []string{}
	for _, card := range hand {
		cardStrings = append(cardStrings, card.String())
	}
	return strings.Join(cardStrings, ", ")
}
