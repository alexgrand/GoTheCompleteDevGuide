package main

import "fmt"

// Create a new type of deck
// which is a slice of strings
type deck []string


// newDeck creates a new deck of cards
func newDeck() deck {
	cards := deck{}

	cardSuits := []string{"Spades", "Diamonds", "Hearts", "Clubs"}
	cardValues := []string{"Ace", "Two", "Three", "Four"}

	for _, suit := range cardSuits {
		for _, value := range cardValues{
			cards = append(cards, value + " of " + suit)
		}
	}

	return cards
}

// Print all cards in the deck
//
// :param d deck: the deck to print
func (d deck) print() {
	for _, card := range d {
		fmt.Println(card)
	}
}

// Deal a `hand` of cards
func (d deck) deal(handSize int) (deck, deck) {
	return d[:handSize], d[handSize:]
}
