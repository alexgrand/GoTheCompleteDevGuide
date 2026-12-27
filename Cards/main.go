package main

import (
	// "cards/some"
	"fmt"
	"os"
)

func main() {
	// hand, remainingDeck := newDeck().deal(5)

	// hand.print()
	// fmt.Println()
	// remainingDeck.print()
	// fmt.Println()

	// some.Ok()

	deck := newDeck()
	deckBytes := deck.toBytes()

	fmt.Println("Get deck as bytes")

	fmt.Println(deckBytes)

	fmt.Println("Back to deck\n")
	newDeckFromBytes(deckBytes).print()

	fmt.Println("Save deck to file")

	filePermission := os.FileMode(0644)
	fileName := "deck.txt"

	deck.shuffle()
	deck.saveToFile(fileName, filePermission)

	fmt.Println("Read from file\n")
	newDeckFromFile(fileName).print()
}
