package internal

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Store struct {
	DecksDir string
}

func (s Store) SaveDeck(deck Deck) error {
	fileData, err := json.MarshalIndent(deck, "", " ")
	if err != nil {
		return err
	}

	if err = os.MkdirAll(s.DecksDir, 0755); err != nil {
		return err
	}

	fullPath := filepath.Join(s.DecksDir, deck.DeckName+".json")
	return os.WriteFile(fullPath, fileData, 0644)
}

func (s Store) LoadDeck(name string) (Deck, error) {
	data, err := os.ReadFile(filepath.Join(s.DecksDir, name+".json"))
	if err != nil {
		return Deck{}, err
	}

	var deck Deck
	if err = json.Unmarshal(data, &deck); err != nil {
		return Deck{}, err
	}
	return deck, nil
}

func (s Store) DeckPath(name string) string {
	return filepath.Join(s.DecksDir, name+".json")
}

func (s Store) DeleteDeck(name string) error {
	return os.Remove(s.DeckPath(name))
}

func (s Store) ListDecks() error {
	entries, err := os.ReadDir(s.DecksDir)
	if err != nil {
		return err
	}

	if len(entries) == 0 {
		fmt.Println("No decks found. Create one with: flashy create <name>")
		return nil
	}
	for _, entry := range entries {
		fmt.Println(strings.TrimSuffix(entry.Name(), ".json"))
	}
	return nil
}
