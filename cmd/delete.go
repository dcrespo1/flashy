package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a deck or a card from a deck",
}

var deleteDeckCmd = &cobra.Command{
	Use:   "deck <name>",
	Short: "Delete a deck",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		s, err := newStore()
		if err != nil {
			fmt.Println("Error loading config:", err)
			return
		}
		name := strings.Join(args, " ")
		fmt.Printf("Delete deck \"%s\"? This cannot be undone. (y/n): ", name)
		var response string
		fmt.Scan(&response)
		if strings.ToLower(strings.TrimSpace(response)) != "y" {
			fmt.Println("Cancelled.")
			return
		}
		if err := s.DeleteDeck(name); err != nil {
			fmt.Println("Error deleting deck:", err)
			return
		}
		fmt.Printf("Deleted deck \"%s\".\n", name)
	},
}

var deleteCardCmd = &cobra.Command{
	Use:   "card <deck> <index>",
	Short: "Delete a card from a deck by index",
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

		removed := deck.Cards[idx]
		deck.Cards = append(deck.Cards[:idx], deck.Cards[idx+1:]...)

		if err := s.SaveDeck(deck); err != nil {
			fmt.Println("Error saving deck:", err)
			return
		}
		fmt.Printf("Deleted card %d: \"%s\"\n", idx, removed.Question)
	},
}

func init() {
	deleteCmd.AddCommand(deleteDeckCmd)
	deleteCmd.AddCommand(deleteCardCmd)
	rootCmd.AddCommand(deleteCmd)
}
