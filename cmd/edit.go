package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

var editCmd = &cobra.Command{
	Use:   "edit <deck> <index>",
	Short: "Edit a card in a deck by index",
	Args:  cobra.MinimumNArgs(2),
	Run: func(cmd *cobra.Command, args []string) {
		s, err := newStore()
		if err != nil {
			fmt.Println("Error loading config:", err)
			return
		}

		idxStr := args[len(args)-1]
		deckName := strings.Join(args[:len(args)-1], " ")

		idx, err := strconv.Atoi(idxStr)
		if err != nil {
			fmt.Printf("Invalid index: %s\n", idxStr)
			return
		}

		deck, err := s.LoadDeck(deckName)
		if err != nil {
			fmt.Println("Error loading deck:", err)
			return
		}

		if idx < 0 || idx >= len(deck.Cards) {
			fmt.Printf("Index out of range. Deck \"%s\" has %d card(s) (0-%d).\n", deckName, len(deck.Cards), len(deck.Cards)-1)
			return
		}

		card := &deck.Cards[idx]
		scanner := bufio.NewScanner(os.Stdin)

		fmt.Printf("Question [%s]: ", card.Question)
		scanner.Scan()
		if q := strings.TrimSpace(scanner.Text()); q != "" {
			card.Question = q
		}

		fmt.Printf("Answer [%s]: ", card.Answer)
		scanner.Scan()
		if a := strings.TrimSpace(scanner.Text()); a != "" {
			card.Answer = a
		}

		if err := s.SaveDeck(deck); err != nil {
			fmt.Println("Error saving deck:", err)
			return
		}
		fmt.Printf("Updated card %d in \"%s\".\n", idx, deckName)
	},
}

func init() {
	rootCmd.AddCommand(editCmd)
}
