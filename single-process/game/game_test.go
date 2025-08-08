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
func withTestDiceRoller(t *testing.T, rollValue int) *Game {
	game, err := NewGame(2)
	if err != nil {
		t.Fatalf("Failed to create a new game: %v", err)
	}
	game.diceRoller = &MockRoller{RollValue: rollValue}
	return game
}

func TestNewGame(t *testing.T) {
	game, err := NewGame(2)
	if err != nil {
		t.Fatalf("Failed to create a new game: %v", err)
	}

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

func TestNewGame_Validation(t *testing.T) {
	testCases := []struct {
		name        string
		numPlayers  int
		wantErr     bool
	}{
		{"too few players", 1, true},
		{"minimum players", 2, false},
		{"maximum players", 5, false},
		{"too many players", 6, true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewGame(tc.numPlayers)
			if (err != nil) != tc.wantErr {
				t.Errorf("NewGame() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestRollDice(t *testing.T) {
	game := withTestDiceRoller(t, 4)

	roll := game.RollDice()

	if roll != 4 {
		t.Errorf("Expected roll to be 4, but got %d", roll)
	}
}

func TestMovePlayer(t *testing.T) {
	t.Run("a simple move", func(t *testing.T) {
		game, _ := NewGame(2)
		game.MovePlayer(5)

		if game.Players[0].Position != 5 {
			t.Errorf("Expected player position to be 5, but got %d", game.Players[0].Position)
		}
	})

	t.Run("a move that overshoots the final space", func(t *testing.T) {
		game, _ := NewGame(2)
		game.Players[0].Position = 120
		game.MovePlayer(5)

		if game.Players[0].Position != 119 {
			t.Errorf("Expected player position to be 119, but got %d", game.Players[0].Position)
		}
	})

	t.Run("a move that results in a game win", func(t *testing.T) {
		game, _ := NewGame(2)
		game.Players[0].Position = 120
		game.MovePlayer(2)

		if game.Winner == nil {
			t.Fatal("Expected a winner, but got nil")
		}

		if game.Winner.Name != "A" {
			t.Errorf("Expected winner to be 'A', but got %s", game.Winner.Name)
		}
	})
}

func TestNextTurn(t *testing.T) {
	game, _ := NewGame(2)

	if game.CurrentTurn != 0 {
		t.Errorf("Expected current turn to be 0, but got %d", game.CurrentTurn)
	}

	game.NextTurn()

	if game.CurrentTurn != 1 {
		t.Errorf("Expected current turn to be 1, but got %d", game.CurrentTurn)
	}

	game.NextTurn()

	if game.CurrentTurn != 0 {
		t.Errorf("Expected current turn to be 0, but got %d", game.CurrentTurn)
	}
}
