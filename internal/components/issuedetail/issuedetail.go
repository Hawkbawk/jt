// Package issuedetail is the modal that shows an issue's details.
package issuedetail

import (
	"fmt"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/hawkbawk/jt/internal/components/issueview"
	"github.com/hawkbawk/jt/internal/components/pane"
	"github.com/hawkbawk/jt/internal/jira"
	"github.com/hawkbawk/jt/internal/keys"
	"github.com/hawkbawk/jt/internal/styles"
	"github.com/hawkbawk/jt/internal/tui/tuimsg"
)

// Model shows an issue's details.
type Model struct {
	Issue *issueview.Model
}

// New returns a model that loads issueKey with the extra fields of board
// boardID, or of a board the backend chooses when it's zero, and renders its
// description with md.
func New(b issueview.Backend, issueKey string, boardID int, md issueview.Markdown) *Model {
	return &Model{Issue: issueview.Details(b, issueKey, boardID, md)}
}

// NewLoaded returns a model that shows detail, which the caller already loaded.
func NewLoaded(b issueview.Backend, detail *jira.IssueDetail, md issueview.Markdown) *Model {
	return &Model{Issue: issueview.LoadedDetails(b, detail, md)}
}

// Init implements tea.Model.
func (p *Model) Init() tea.Cmd { return p.Issue.Init() }

// Update implements tea.Model.
func (p *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if key.Matches(msg, keys.Get().Close) {
			return p, tuimsg.Close()
		}
		if cmd := pane.URLAction(msg, p.Issue.Key()); cmd != nil {
			return p, cmd
		}
	}
	_, cmd := p.Issue.Update(msg)
	return p, cmd
}

// Title implements modal.Titled.
func (p *Model) Title() string { return p.Issue.Title() }

// Footer implements modal.Footed.
func (p *Model) Footer() (string, help.KeyMap) {
	if !p.Issue.Ready() {
		return "", nil
	}
	return styles.Dim().Render(fmt.Sprintf("%3.f%% · ", p.Issue.ScrollPercent()*100)), newViewKeys()
}

// View implements tea.Model.
func (p *Model) View() tea.View { return p.Issue.View() }

// viewKeyMap is the help footer under an issue's details.
type viewKeyMap struct {
	scroll, topBottom, yank, open, close key.Binding
}

func newViewKeys() viewKeyMap {
	k := keys.Get()
	return viewKeyMap{scroll: k.Scroll, topBottom: k.TopBottom, yank: k.Yank, open: k.Open, close: k.Close}
}

// ShortHelp implements help.KeyMap.
func (k viewKeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.scroll, k.topBottom, k.yank, k.open, k.close}
}

// FullHelp implements help.KeyMap.
func (k viewKeyMap) FullHelp() [][]key.Binding { return [][]key.Binding{k.ShortHelp()} }
