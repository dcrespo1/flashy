package cmd

import (
	"fmt"
	"strings"

	"github.com/dcrespo1/flashy/internal"
	"github.com/spf13/cobra"
)

var createCmd = &cobra.Command{
	Use:   "create [deck name]",
	Short: "Create a new flashcard deck",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		s, err := newStore()
		if err != nil {
			fmt.Println("Error loading config:", err)
			return
		}
		deck := internal.CreateDeck(strings.Join(args, " "))
		if err := s.SaveDeck(deck); err != nil {
			fmt.Println("Error saving deck:", err)
			return
		}
		fmt.Println("Created Deck:", deck.DeckName)
	},
}

func init() {
	rootCmd.AddCommand(createCmd)
}
