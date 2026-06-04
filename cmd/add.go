package cmd

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/dcrespo1/flashy/internal"
	"github.com/spf13/cobra"
)

var fromFile string

var addCmd = &cobra.Command{
	Use:   "add [deck]",
	Short: "Add cards to a deck, or import a deck from a JSON file",
	Run: func(cmd *cobra.Command, args []string) {
		s, err := newStore()
		if err != nil {
			fmt.Println("Error loading config:", err)
			return
		}
		if fromFile != "" {
			runImport(s, fromFile)
			return
		}
		if len(args) == 0 {
			fmt.Println("Error: provide a deck name or use --from <file.json>")
			return
		}
		runAdd(s, strings.Join(args, " "))
	},
}

func runAdd(s internal.Store, deckName string) {
	deck, err := s.LoadDeck(deckName)
	if err != nil {
		fmt.Printf("Deck \"%s\" not found. Create it first with: flashy create %s\n", deckName, deckName)
		return
	}

	scanner := bufio.NewScanner(os.Stdin)
	added := 0
	for {
		fmt.Print("Question: ")
		scanner.Scan()
		question := strings.TrimSpace(scanner.Text())
		if question == "" {
			fmt.Println("Question cannot be empty.")
			continue
		}

		fmt.Print("Answer: ")
		scanner.Scan()
		answer := strings.TrimSpace(scanner.Text())
		if answer == "" {
			fmt.Println("Answer cannot be empty.")
			continue
		}

		deck.Cards = append(deck.Cards, internal.Card{Question: question, Answer: answer})
		added++

		fmt.Print("Add another? (y/n): ")
		scanner.Scan()
		if strings.ToLower(strings.TrimSpace(scanner.Text())) != "y" {
			break
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading input:", err)
		return
	}

	if err := s.SaveDeck(deck); err != nil {
		fmt.Println("Error saving deck:", err)
		return
	}
	fmt.Printf("Added %d card(s) to \"%s\" (%d total).\n", added, deck.DeckName, len(deck.Cards))
}

func runImport(s internal.Store, path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	var deck internal.Deck
	if err := json.Unmarshal(data, &deck); err != nil {
		fmt.Println("Invalid deck format:", err)
		return
	}
	if deck.DeckName == "" {
		fmt.Println("Error: JSON file is missing deck_name.")
		return
	}

	sanitized := internal.SanitizeDeckName(deck.DeckName)
	if sanitized != deck.DeckName {
		fmt.Printf("Deck name sanitized: \"%s\" → \"%s\"\n", deck.DeckName, sanitized)
		deck.DeckName = sanitized
	}

	_, loadErr := s.LoadDeck(deck.DeckName)
	if loadErr == nil {
		fmt.Printf("Deck \"%s\" already exists. Overwrite? (y/n): ", deck.DeckName)
		var response string
		fmt.Scan(&response)
		if strings.ToLower(strings.TrimSpace(response)) != "y" {
			scanner := bufio.NewScanner(os.Stdin)
			fmt.Print("Enter new deck name: ")
			scanner.Scan()
			newName := strings.TrimSpace(scanner.Text())
			if newName == "" {
				fmt.Println("Import cancelled.")
				return
			}
			deck.DeckName = internal.SanitizeDeckName(newName)
		}
	}

	if err := s.SaveDeck(deck); err != nil {
		fmt.Println("Error saving deck:", err)
		return
	}
	fmt.Printf("Imported \"%s\" with %d card(s).\n", deck.DeckName, len(deck.Cards))
}

func init() {
	addCmd.Flags().StringVar(&fromFile, "from", "", "Import a deck from a JSON file")
	rootCmd.AddCommand(addCmd)
}
