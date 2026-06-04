package internal

import (
	"os"
	"testing"
)

func tempStore(t *testing.T) Store {
	t.Helper()
	dir, err := os.MkdirTemp("", "flashy-test-*")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	return Store{DecksDir: dir}
}

func TestSaveAndLoadDeck(t *testing.T) {
	s := tempStore(t)
	deck := Deck{
		DeckName: "test",
		Cards:    []Card{{Question: "Q1", Answer: "A1"}},
	}
	if err := s.SaveDeck(deck); err != nil {
		t.Fatal(err)
	}
	got, err := s.LoadDeck("test")
	if err != nil {
		t.Fatal(err)
	}
	if got.DeckName != deck.DeckName {
		t.Errorf("DeckName: got %q, want %q", got.DeckName, deck.DeckName)
	}
	if len(got.Cards) != 1 || got.Cards[0].Question != "Q1" || got.Cards[0].Answer != "A1" {
		t.Errorf("unexpected cards: %+v", got.Cards)
	}
}

func TestLoadDeckNotFound(t *testing.T) {
	s := tempStore(t)
	_, err := s.LoadDeck("nonexistent")
	if err == nil {
		t.Error("expected error for missing deck, got nil")
	}
}

func TestDeleteDeck(t *testing.T) {
	s := tempStore(t)
	if err := s.SaveDeck(CreateDeck("to-delete")); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteDeck("to-delete"); err != nil {
		t.Fatal(err)
	}
	_, err := s.LoadDeck("to-delete")
	if err == nil {
		t.Error("expected error after delete, got nil")
	}
}

func TestDeleteDeckNotFound(t *testing.T) {
	s := tempStore(t)
	err := s.DeleteDeck("nonexistent")
	if err == nil {
		t.Error("expected error deleting nonexistent deck, got nil")
	}
}

func TestListDecksEmpty(t *testing.T) {
	s := tempStore(t)
	if err := s.ListDecks(); err != nil {
		t.Errorf("ListDecks on empty store should not error, got: %v", err)
	}
}

func TestListDecksWithDecks(t *testing.T) {
	s := tempStore(t)
	for _, name := range []string{"alpha", "beta", "gamma"} {
		if err := s.SaveDeck(CreateDeck(name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.ListDecks(); err != nil {
		t.Errorf("ListDecks should not error, got: %v", err)
	}
}

func TestDeckPath(t *testing.T) {
	s := Store{DecksDir: "/some/dir"}
	got := s.DeckPath("my-deck")
	want := "/some/dir/my-deck.json"
	if got != want {
		t.Errorf("DeckPath: got %q, want %q", got, want)
	}
}

func TestSaveDeckPreservesCards(t *testing.T) {
	s := tempStore(t)
	deck := Deck{
		DeckName: "cards-test",
		Cards: []Card{
			{Question: "Q1", Answer: "A1", Rating: Know},
			{Question: "Q2", Answer: "A2", Rating: NeedsWork},
		},
	}
	if err := s.SaveDeck(deck); err != nil {
		t.Fatal(err)
	}
	got, err := s.LoadDeck("cards-test")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Cards) != 2 {
		t.Fatalf("expected 2 cards, got %d", len(got.Cards))
	}
	if got.Cards[0].Rating != Know {
		t.Errorf("card 0 rating: got %v, want %v", got.Cards[0].Rating, Know)
	}
	if got.Cards[1].Rating != NeedsWork {
		t.Errorf("card 1 rating: got %v, want %v", got.Cards[1].Rating, NeedsWork)
	}
}
