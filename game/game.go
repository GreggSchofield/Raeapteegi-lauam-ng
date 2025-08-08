// Package game provides the core data structures for our game
package game

// TotalSpaces represents the final space on the board
const TotalSpaces = 122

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
	}
}
