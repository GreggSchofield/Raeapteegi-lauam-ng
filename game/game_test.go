package game

import (
	"testing"
)

func TestNewGame(t *testing.T) {
	game := NewGame(2)

	if len(game.Players) != 2 {
		t.Errorf("Expected 2 players, but got %d", len(game.Players))
	}

	if game.Players[0].Name != "A" {
		t.Errorf("Expected player 1's name to be 'A', but got %s", game.Players[0].Name)
	}

	if game.Players[1].Name != "B" {
		t.Errorf("Expected player 2's name to be 'B', but got %s", game.Players[1].Name)
	}

	if game.TotalSpaces != 122 {
		t.Errorf("Expected 122 total spaces, but got %d", game.TotalSpaces)
	}
}
