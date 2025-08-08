package game

import (
	"math/rand"
	"time"
)

// TotalSpaces represents the final space on the board
const TotalSpaces = 122

// DiceRoller defines the interface for rolling a die.
type DiceRoller interface {
	Roll() int
}

// StandardRoller is the standard implementation of DiceRoller using math/rand.
type StandardRoller struct{}

// Roll simulates rolling a six-sided die.
func (s *StandardRoller) Roll() int {
	return rand.Intn(6) + 1
}

func init() {
	rand.New(rand.NewSource(time.Now().UnixNano()))
}

// Player represents a player in the game.
type Player struct {
	Name     string
	Position int
}

// Game represents the state of the game.
type Game struct {
	Players     []Player
	CurrentTurn int
	TotalSpaces int
	diceRoller  DiceRoller
}

// NewGame creates a new game with the given number of players.
func NewGame(numPlayers int) *Game {
	players := make([]Player, numPlayers)
	for i := 0; i < numPlayers; i++ {
		players[i] = Player{Name: string(rune('A' + i))}
	}

	return &Game{
		Players:     players,
		CurrentTurn: 0,
		TotalSpaces: TotalSpaces,
		diceRoller:  &StandardRoller{},
	}
}

// RollDice uses the game's DiceRoller to roll the die.
func (g *Game) RollDice() int {
	return g.diceRoller.Roll()
}
