package board

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/hawkbawk/jt/internal/jira"
)

func TestCardWidth(t *testing.T) {
	c := renderCard(jira.Issue{Key: "WIDGETS-10891", Assignee: jira.Option{Name: "Sam Example"}, Summary: "x"}, false, 40)
	if w := lipgloss.Width(c); w != 40 || lipgloss.Height(c) != 2+1+summaryLines {
		t.Fatalf("w=%d h=%d\n%s", w, lipgloss.Height(c), c)
	}
}

func TestCardFooterJoinsExtraFields(t *testing.T) {
	iss := jira.Issue{Key: "A-1", Summary: "x", Extra: []jira.ExtraField{
		{Name: "Team", Value: "Blue"}, {Name: "Notes"}, {Name: "Reviewers", Value: "Sam Example"},
	}}
	c := ansi.Strip(renderCard(iss, false, 40))
	if h := lipgloss.Height(c); h != cardHeight+maxFooterLines {
		t.Errorf("height = %d\n%s", h, c)
	}
	if !strings.Contains(c, "Blue · Sam Example") {
		t.Errorf("footer missing joined values\n%s", c)
	}

	iss.Extra = iss.Extra[:1]
	if h := lipgloss.Height(renderCard(iss, false, 40)); h != cardHeight+1 {
		t.Errorf("one field: height = %d", h)
	}
}
