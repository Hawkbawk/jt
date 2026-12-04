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

func TestCardFooterSplitsExtraFields(t *testing.T) {
	iss := jira.Issue{Key: "A-1", Summary: "x", Extra: []jira.ExtraValue{{Name: "Team", Value: "Blue"}, {Name: "Owner", Value: "Sam Example"}}}
	c := ansi.Strip(renderCard(iss, false, 40, footerLines))
	if h := lipgloss.Height(c); h != cardHeight+footerLines {
		t.Errorf("height = %d\n%s", h, c)
	}
	lines := strings.Split(c, "\n")
	footer := strings.Trim(lines[len(lines)-2], "│ ")
	if !strings.HasPrefix(footer, "Team: Blue") || !strings.HasSuffix(footer, "Owner: Sam Example") {
		t.Errorf("footer should hold the first field left and the second right\n%s", c)
	}

	right := jira.Issue{Key: "A-3", Summary: "x", Extra: []jira.ExtraValue{{Name: "Team"}, {Name: "Owner", Value: "Sam Example"}}}
	lines = strings.Split(ansi.Strip(renderCard(right, false, 40, footerLines)), "\n")
	if f := lines[len(lines)-2]; !strings.HasPrefix(f, "│ ") || !strings.HasSuffix(f, "Owner: Sam Example │") {
		t.Errorf("lone second field should stay right: %q", f)
	}

	// A card with nothing set keeps the board's footer height.
	if h := lipgloss.Height(renderCard(jira.Issue{Key: "A-2"}, false, 40, 1)); h != cardHeight+1 {
		t.Errorf("empty footer: height = %d", h)
	}
}
