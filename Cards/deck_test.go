package main

import (
	"fmt"
	"os"
	"testing"
)

// Test for newDeck function
func TestNewDeck(t *testing.T) {
	d := newDeck()
	if len(d) != 16 {
		t.Errorf("Expected 16 cards, got %v", len(d))
	}

	if d[0] != "Ace of Spades" {
		t.Errorf("Expected Ace of Spades, got %v", d[0])
	}

	if d[len(d)-1] != "Four of Clubs" {
		t.Errorf("Expected Four of Clubs, got %v", d[len(d)-1])
	}
}

func TestWriteToFile(t *testing.T) {
	// create temp file path
	tmpDir := t.TempDir()
	filepath := tmpDir + "/deck.txt"

	d := newDeck()
	d.shuffle()
	d.saveToFile(filepath, 0444)

	fmt.Println("Saved to", filepath)

	if _, err := os.Stat(filepath); err != nil {
		t.Errorf("File not created")
	}
	// wrong perms
	if fi, _ := os.Stat(filepath); fi.Mode().Perm() != 0444 {
		t.Errorf("Expected perms 0444")
	}
	// assert deck length
	if len(d) != 16 {
		t.Errorf("Expected 16 cards, got %v", len(d))
	}
	// load from file
	loaded := newDeckFromFile(filepath)
	if len(loaded) != 16 {
		t.Errorf("Expected 16 cards, got %v", len(loaded))
	}

	// compare original and loaded deck slices
	for i := range d {
		if d[i] != loaded[i] {
			t.Errorf("Expected %v, got %v", d[i], loaded[i])
		}
	}
}
