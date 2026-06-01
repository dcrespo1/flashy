package cmd

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var fromFile string

var addCmd = &cobra.Command{
	Use:   "add [deck]",
	Short: "Add cards to a deck, or import a deck from a JSON file",
	Run: func(cmd *cobra.Command, args []string) {
		if fromFile != "" {
			runImport(fromFile)
			return
		}
		if len(args) == 0 {
			fmt.Println("Error: provide a deck name or use --from <file.json>")
			return
		}
		runAdd(strings.Join(args, " "))
	},
}

func runAdd(deckName string) {
	deck, err := LoadDeck(deckName)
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

		deck.Cards = append(deck.Cards, Card{Question: question, Answer: answer})
		added++

		fmt.Print("Add another? (y/n): ")
		scanner.Scan()
		if strings.ToLower(strings.TrimSpace(scanner.Text())) != "y" {
			break
		}
	}

	if err := SaveDeck(deck); err != nil {
		fmt.Println("Error saving deck:", err)
		return
	}
	fmt.Printf("Added %d card(s) to \"%s\" (%d total).\n", added, deck.DeckName, len(deck.Cards))
}

func runImport(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("Error reading file:", err)
		return
	}

	var deck Deck
	if err := json.Unmarshal(data, &deck); err != nil {
		fmt.Println("Invalid deck format:", err)
		return
	}
	if deck.DeckName == "" {
		fmt.Println("Error: JSON file is missing deck_name.")
		return
	}

	_, loadErr := LoadDeck(deck.DeckName)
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
			deck.DeckName = newName
		}
	}

	if err := SaveDeck(deck); err != nil {
		fmt.Println("Error saving deck:", err)
		return
	}
	fmt.Printf("Imported \"%s\" with %d card(s).\n", deck.DeckName, len(deck.Cards))
}

func init() {
	addCmd.Flags().StringVar(&fromFile, "from", "", "Import a deck from a JSON file")
	rootCmd.AddCommand(addCmd)
}
