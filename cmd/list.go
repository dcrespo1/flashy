package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list [deck]",
	Short: "List all decks, or all cards in a deck",
	Run: func(cmd *cobra.Command, args []string) {
		s, err := newStore()
		if err != nil {
			fmt.Println("Error loading config:", err)
			return
		}
		if len(args) == 0 {
			if err := s.ListDecks(); err != nil {
				fmt.Println("Error listing decks:", err)
			}
			return
		}

		deckName := strings.Join(args, " ")
		deck, err := s.LoadDeck(deckName)
		if err != nil {
			fmt.Printf("Deck \"%s\" not found.\n", deckName)
			return
		}
		if len(deck.Cards) == 0 {
			fmt.Printf("Deck \"%s\" has no cards.\n", deckName)
			return
		}
		for i, card := range deck.Cards {
			fmt.Printf("[%d] Q: %s\n    A: %s\n", i, card.Question, card.Answer)
		}
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}
