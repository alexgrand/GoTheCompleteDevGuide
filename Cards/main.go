package main

import (
	"cards/some"
	"fmt"
)

func main() {
	hand, remainingDeck := newDeck().deal(5)

	hand.print()
	fmt.Println()
	remainingDeck.print()
	fmt.Println()

	some.Ok()
}
