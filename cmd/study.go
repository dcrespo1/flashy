package cmd

import (
	"fmt"
	"math/rand"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/dcrespo1/flashy/internal"
	"github.com/spf13/cobra"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("12"))

	cardStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("8")).
			Padding(1, 3).
			Width(64)

	questionStyle = lipgloss.NewStyle().
			Bold(true)

	answerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("10"))

	hintStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("8")).
			Italic(true)

	knowStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("10")).
			Bold(true)

	needsStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("11")).
			Bold(true)
)

type studyPhase int

const (
	phaseQuestion studyPhase = iota
	phaseAnswer
	phaseDone
)

type studyModel struct {
	deck      internal.Deck
	store     internal.Store
	index     int
	phase     studyPhase
	know      int
	needsWork int
	saveErr   error
}

func (m studyModel) Init() tea.Cmd { return nil }

func (m studyModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	switch keyMsg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit

	case " ", "enter":
		if m.phase == phaseQuestion {
			m.phase = phaseAnswer
		}

	case "k", "K":
		if m.phase == phaseAnswer {
			m.deck.Cards[m.index].Rating = internal.Know
			m.know++
			return m.advance()
		}

	case "n", "N":
		if m.phase == phaseAnswer {
			m.deck.Cards[m.index].Rating = internal.NeedsWork
			m.needsWork++
			return m.advance()
		}
	}

	return m, nil
}

func (m studyModel) advance() (tea.Model, tea.Cmd) {
	m.index++
	if m.index >= len(m.deck.Cards) {
		m.saveErr = m.store.SaveDeck(m.deck)
		m.phase = phaseDone
	} else {
		m.phase = phaseQuestion
	}
	return m, nil
}

func (m studyModel) View() string {
	total := len(m.deck.Cards)

	switch m.phase {
	case phaseQuestion:
		card := m.deck.Cards[m.index]
		header := titleStyle.Render(fmt.Sprintf("%s  [%d/%d]", m.deck.DeckName, m.index+1, total))
		body := questionStyle.Render(card.Question) + "\n\n" +
			hintStyle.Render("press space to reveal answer  •  q to quit")
		return "\n" + header + "\n" + cardStyle.Render(body) + "\n"

	case phaseAnswer:
		card := m.deck.Cards[m.index]
		header := titleStyle.Render(fmt.Sprintf("%s  [%d/%d]", m.deck.DeckName, m.index+1, total))
		body := questionStyle.Render(card.Question) + "\n\n" +
			answerStyle.Render(card.Answer) + "\n\n" +
			knowStyle.Render("[k] know") + "   " + needsStyle.Render("[n] needs work")
		return "\n" + header + "\n" + cardStyle.Render(body) + "\n"

	case phaseDone:
		if m.saveErr != nil {
			return fmt.Sprintf("Error saving progress: %v\n", m.saveErr)
		}
		pct := func(n int) string {
			if total == 0 {
				return "0%"
			}
			return fmt.Sprintf("%d%%", n*100/total)
		}
		header := titleStyle.Render("Results: " + m.deck.DeckName)
		body := knowStyle.Render(fmt.Sprintf("Know        %d/%d  (%s)", m.know, total, pct(m.know))) + "\n" +
			needsStyle.Render(fmt.Sprintf("Needs work  %d/%d  (%s)", m.needsWork, total, pct(m.needsWork))) + "\n\n" +
			hintStyle.Render("[q] quit")
		return "\n" + header + "\n" + cardStyle.Render(body) + "\n"
	}

	return ""
}

var studyCmd = &cobra.Command{
	Use:   "study <deck>",
	Short: "Study a deck of flashcards",
	Run: func(cmd *cobra.Command, args []string) {
		s, err := newStore()
		if err != nil {
			fmt.Println("Error loading config:", err)
			return
		}

		if len(args) == 0 {
			fmt.Println("Available decks:")
			s.ListDecks()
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

		rand.Shuffle(len(deck.Cards), func(i, j int) {
			deck.Cards[i], deck.Cards[j] = deck.Cards[j], deck.Cards[i]
		})

		p := tea.NewProgram(studyModel{deck: deck, store: s})
		if _, err := p.Run(); err != nil {
			fmt.Println("Error running study session:", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(studyCmd)
}
