package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/dcrespo1/flashy/internal"
	"github.com/spf13/cobra"
)

var studyCmd = &cobra.Command{
	Use:   "study <deck>",
	Short: "Study a deck of flashcards",
	Args:  cobra.MinimumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		s, err := newStore()
		if err != nil {
			fmt.Println("Error loading config:", err)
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

		scanner := bufio.NewScanner(os.Stdin)
		know, needsWork := 0, 0
		total := len(deck.Cards)

		for i := range deck.Cards {
			card := &deck.Cards[i]
			fmt.Printf("\n[%d/%d] Q: %s\n", i+1, total, card.Question)
			fmt.Print("Press enter to reveal answer...")
			scanner.Scan()

			fmt.Printf("A: %s\n", card.Answer)
			fmt.Print("Rate: (k)now / (n)eeds work: ")

			for {
				scanner.Scan()
				switch strings.ToLower(strings.TrimSpace(scanner.Text())) {
				case "k":
					card.Rating = internal.Know
					know++
					goto next
				case "n":
					card.Rating = internal.NeedsWork
					needsWork++
					goto next
				default:
					fmt.Print("Enter k or n: ")
				}
			}
		next:
		}

		if err := scanner.Err(); err != nil {
			fmt.Println("Error reading input:", err)
			return
		}

		if err := s.SaveDeck(deck); err != nil {
			fmt.Println("Error saving progress:", err)
			return
		}

		fmt.Printf("\n--- Results for \"%s\" ---\n", deck.DeckName)
		fmt.Printf("Know:       %d/%d\n", know, total)
		fmt.Printf("Needs work: %d/%d\n", needsWork, total)
	},
}

func init() {
	rootCmd.AddCommand(studyCmd)
}
