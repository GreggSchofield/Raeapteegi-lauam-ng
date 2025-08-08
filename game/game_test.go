package game

import (
	"testing"
)

// MockRoller is a mock implementation of the DiceRoller interface for testing.
type MockRoller struct {
	RollValue int
}

// Roll returns the mock roll value.
func (m *MockRoller) Roll() int {
	return m.RollValue
}

// withTestDiceRoller is a helper function to create a new game with a mock dice roller.
func withTestDiceRoller(rollValue int) *Game {
	game := NewGame(2)
	game.diceRoller = &MockRoller{RollValue: rollValue}
	return game
}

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

func TestRollDice(t *testing.T) {
	game := withTestDiceRoller(4)

	roll := game.RollDice()

	if roll != 4 {
		t.Errorf("Expected roll to be 4, but got %d", roll)
	}
}
