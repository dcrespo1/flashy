package internal

import (
	"regexp"
	"strings"
)

var multiHyphen = regexp.MustCompile(`-{2,}`)

func SanitizeDeckName(name string) string {
	name = strings.ToLower(name)
	name = strings.ReplaceAll(name, "&", "and")
	var b strings.Builder
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else {
			b.WriteRune('-')
		}
	}
	name = multiHyphen.ReplaceAllString(b.String(), "-")
	return strings.Trim(name, "-")
}

type Rating int

const (
    Unrated   Rating = 0
    Know      Rating = 1
    NeedsWork Rating = 2
)

type Card struct {
    Question string `json:"question"`
    Answer   string `json:"answer"`
    Rating   Rating `json:"rating,omitempty"`
}

type Deck struct {
    DeckName string `json:"deck_name"`
    Cards    []Card `json:"cards"`
}

type StudySession struct {
    Deck           Deck
    Ratings        map[int]Rating
    TotalCards     int
    KnowCount      int
    NeedsWorkCount int
}


func CreateDeck(name string) Deck{
	return Deck{
		DeckName: name,
		Cards: []Card{},
	}
}