package internal

import "testing"

func TestSanitizeDeckName(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"Dogs: Breeds, Biology & Behavior", "dogs-breeds-biology-and-behavior"},
		{"Simple Name", "simple-name"},
		{"already-valid", "already-valid"},
		{"Multiple   Spaces", "multiple-spaces"},
		{"Special!@#$Characters", "special-characters"},
		{"123 Numbers", "123-numbers"},
		{"  Leading & Trailing  ", "leading-and-trailing"},
		{"Go Programming", "go-programming"},
	}
	for _, c := range cases {
		got := SanitizeDeckName(c.input)
		if got != c.want {
			t.Errorf("SanitizeDeckName(%q) = %q, want %q", c.input, got, c.want)
		}
	}
}

func TestCreateDeck(t *testing.T) {
	deck := CreateDeck("test-deck")
	if deck.DeckName != "test-deck" {
		t.Errorf("DeckName: got %q, want %q", deck.DeckName, "test-deck")
	}
	if len(deck.Cards) != 0 {
		t.Errorf("expected empty cards slice, got %d cards", len(deck.Cards))
	}
}
