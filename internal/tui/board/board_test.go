package board

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/hawkbawk/jt/internal/jira"
)

func TestCardWidth(t *testing.T) {
	c := renderCard(jira.Issue{Key: "WIDGETS-10891", Assignee: jira.Option{Name: "Sam Example"}, Summary: "x"}, false, 40, 0)
	if w := lipgloss.Width(c); w != 40 || lipgloss.Height(c) != 2+1+summaryLines {
		t.Fatalf("w=%d h=%d\n%s", w, lipgloss.Height(c), c)
	}
}

func TestCardFooterJoinsExtraFields(t *testing.T) {
	iss := jira.Issue{Key: "A-1", Summary: "x", Extra: []string{"Blue", "Sam Example"}}
	c := ansi.Strip(renderCard(iss, false, 40, maxFooterLines))
	if h := lipgloss.Height(c); h != cardHeight+maxFooterLines {
		t.Errorf("height = %d\n%s", h, c)
	}
	if !strings.Contains(c, "Blue · Sam Example") {
		t.Errorf("footer missing joined values\n%s", c)
	}

	// A card with nothing set keeps the board's footer height.
	if h := lipgloss.Height(renderCard(jira.Issue{Key: "A-2"}, false, 40, 1)); h != cardHeight+1 {
		t.Errorf("empty footer: height = %d", h)
	}
}
