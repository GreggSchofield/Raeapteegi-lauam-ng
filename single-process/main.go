package main

import (
	"bufio"
	"fmt"
	"log"
	"os"

	"github.com/GreggSchofield/Raeapteegi-lauamang/game"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	g, err := game.NewGame(2)
	if err != nil {
		log.Fatalf("Failed to start game: %v", err)
	}

	fmt.Println("-- Welcome to Raeapteegi lauamäng! 🇪🇪 --")

	for g.Winner == nil {
		fmt.Println("----------------------------------------")
		// Print player positions
		for _, p := range g.Players {
			fmt.Printf("Player %s is at space %d\n", p.Name, p.Position)
		}

		currentPlayer := g.Players[g.CurrentTurn]
		fmt.Printf("\nIt's Player %s's turn. Press Enter to roll the dice...", currentPlayer.Name)
		reader.ReadString('\n')

		roll := g.RollDice()
		fmt.Printf("Player %s rolled a %d\n", currentPlayer.Name, roll)

		g.MovePlayer(roll)

		if g.Winner == nil {
			g.NextTurn()
		}
	}

	fmt.Println("========================================")
	fmt.Printf("🎉 Player %s wins! 🎉\n", g.Winner.Name)
	fmt.Println("========================================")
}
