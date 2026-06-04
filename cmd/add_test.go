package cmd

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/dcrespo1/flashy/internal"
)

func tempStore(t *testing.T) internal.Store {
	t.Helper()
	dir, err := os.MkdirTemp("", "flashy-cmd-test-*")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	return internal.Store{DecksDir: dir}
}

func writeTempDeckJSON(t *testing.T, deck internal.Deck) string {
	t.Helper()
	data, err := json.Marshal(deck)
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.CreateTemp("", "deck-*.json")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Remove(f.Name()) })
	if _, err := f.Write(data); err != nil {
		t.Fatal(err)
	}
	f.Close()
	return f.Name()
}

func pipeStdin(t *testing.T, input string) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.WriteString(input); err != nil {
		t.Fatal(err)
	}
	w.Close()
	old := os.Stdin
	os.Stdin = r
	t.Cleanup(func() {
		os.Stdin = old
		r.Close()
	})
}

func TestRunImportNewDeck(t *testing.T) {
	s := tempStore(t)
	deck := internal.Deck{
		DeckName: "simple",
		Cards:    []internal.Card{{Question: "What is Go?", Answer: "A programming language."}},
	}
	runImport(s, writeTempDeckJSON(t, deck))

	got, err := s.LoadDeck("simple")
	if err != nil {
		t.Fatalf("expected deck to be saved: %v", err)
	}
	if len(got.Cards) != 1 {
		t.Errorf("expected 1 card, got %d", len(got.Cards))
	}
}

func TestRunImportSanitizesDeckName(t *testing.T) {
	s := tempStore(t)
	deck := internal.Deck{
		DeckName: "Dogs: Breeds, Biology & Behavior",
		Cards:    []internal.Card{{Question: "Q", Answer: "A"}},
	}
	runImport(s, writeTempDeckJSON(t, deck))

	const want = "dogs-breeds-biology-and-behavior"
	got, err := s.LoadDeck(want)
	if err != nil {
		t.Fatalf("expected sanitized deck %q to be saved, got error: %v", want, err)
	}
	if got.DeckName != want {
		t.Errorf("DeckName: got %q, want %q", got.DeckName, want)
	}
}

func TestRunImportMissingDeckName(t *testing.T) {
	s := tempStore(t)
	deck := internal.Deck{Cards: []internal.Card{{Question: "Q", Answer: "A"}}}
	runImport(s, writeTempDeckJSON(t, deck))

	entries, _ := os.ReadDir(s.DecksDir)
	if len(entries) != 0 {
		t.Errorf("expected no decks saved for missing deck_name, got %d", len(entries))
	}
}

func TestRunImportInvalidJSON(t *testing.T) {
	s := tempStore(t)
	f, err := os.CreateTemp("", "bad-*.json")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Remove(f.Name()) })
	f.WriteString("not valid json")
	f.Close()

	runImport(s, f.Name())

	entries, _ := os.ReadDir(s.DecksDir)
	if len(entries) != 0 {
		t.Errorf("expected no decks saved for invalid JSON, got %d", len(entries))
	}
}

func TestRunImportFileNotFound(t *testing.T) {
	s := tempStore(t)
	// Should not panic
	runImport(s, "/nonexistent/path/deck.json")
}

func TestRunImportOverwriteYes(t *testing.T) {
	s := tempStore(t)
	original := internal.Deck{
		DeckName: "mytest",
		Cards:    []internal.Card{{Question: "Q1", Answer: "A1"}},
	}
	runImport(s, writeTempDeckJSON(t, original))

	updated := internal.Deck{
		DeckName: "mytest",
		Cards:    []internal.Card{{Question: "Q2", Answer: "A2"}},
	}
	pipeStdin(t, "y\n")
	runImport(s, writeTempDeckJSON(t, updated))

	got, err := s.LoadDeck("mytest")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Cards) == 0 || got.Cards[0].Question != "Q2" {
		t.Errorf("expected overwritten deck with Q2, got %+v", got.Cards)
	}
}

func TestRunImportOverwriteNo(t *testing.T) {
	s := tempStore(t)
	original := internal.Deck{
		DeckName: "mytest",
		Cards:    []internal.Card{{Question: "Q1", Answer: "A1"}},
	}
	runImport(s, writeTempDeckJSON(t, original))

	updated := internal.Deck{
		DeckName: "mytest",
		Cards:    []internal.Card{{Question: "Q2", Answer: "A2"}},
	}
	// Decline overwrite, then cancel rename
	pipeStdin(t, "n\n\n")
	runImport(s, writeTempDeckJSON(t, updated))

	got, err := s.LoadDeck("mytest")
	if err != nil {
		t.Fatal(err)
	}
	if got.Cards[0].Question != "Q1" {
		t.Errorf("expected original Q1 preserved, got %q", got.Cards[0].Question)
	}
}
