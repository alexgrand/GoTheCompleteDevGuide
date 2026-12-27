package main

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
)

// Create a new type of deck
// which is a slice of strings
type deck []string

// newDeck creates a new deck of cards
func newDeck() deck {
	cards := deck{}

	cardSuits := []string{"Spades", "Diamonds", "Hearts", "Clubs"}
	cardValues := []string{"Ace", "Two", "Three", "Four"}

	for _, suit := range cardSuits {
		for _, value := range cardValues {
			cards = append(cards, value+" of "+suit)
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

// Convert the deck into a single string
func (d deck) toString() string {
	return strings.Join([]string(d), ",")
}

// Convert deck into a slice of bytes
func (d deck) toBytes() []byte {
	return []byte(d.toString())
}

// Convert from bytes to deck
func newDeckFromBytes(b []byte) deck {
	return deck(strings.Split(string(b), ","))
}

// Write deck to file
//
// :param filename: the file to save to
// :param perm: file permission
// :return: error if any
func (d deck) saveToFile(filename string, perm os.FileMode) error {
	return os.WriteFile(filename, d.toBytes(), perm)
}

// Read from file
//
// :param file: the file to read from
//
// :return: the deck read from file
func newDeckFromFile(file string) deck {
	var err error
	bs, err := os.ReadFile(file)
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
	return deck(strings.Split(string(bs), ","))
}

// Shuffle the deck
func (d deck) shuffle() {
	for i := range d {
		newPosition := rand.Intn(len(d))
		d[i], d[newPosition] = d[newPosition], d[i]
	}
}
