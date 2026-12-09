package screen

import (
	"fmt"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/hawkbawk/jt/internal/components/issueassign"
	"github.com/hawkbawk/jt/internal/components/issuecomments"
	"github.com/hawkbawk/jt/internal/components/issuedetail"
	"github.com/hawkbawk/jt/internal/components/issueedit"
	"github.com/hawkbawk/jt/internal/components/issuemove"
	"github.com/hawkbawk/jt/internal/components/issueview"
	"github.com/hawkbawk/jt/internal/jira"
	"github.com/hawkbawk/jt/internal/keys"
	"github.com/hawkbawk/jt/internal/styles"
	"github.com/hawkbawk/jt/internal/system"
	"github.com/hawkbawk/jt/internal/tui/modal"
	"github.com/hawkbawk/jt/internal/tui/tuimsg"
)

// ActionDoneMsg reports the result of a yank or open.
type ActionDoneMsg struct {
	status string
	err    error
}

// Display returns the status line text for the result.
func (m ActionDoneMsg) Display() string {
	if m.err != nil {
		return styles.Error().Render(m.err.Error())
	}
	return m.status
}

// IssueActions maps keys to actions on a focused issue. Both the board and the
// search results use it.
type IssueActions struct {
	backend  IssueBackend
	MD       issueview.Markdown
	CopyText func(string) error
	OpenURL  func(string) error
}

// NewIssueActions returns the actions for issues in b.
func NewIssueActions(b IssueBackend) IssueActions {
	return IssueActions{
		backend:  b,
		MD:       styles.Markdown,
		CopyText: system.CopyToClipboard,
		OpenURL:  system.OpenInBrowser,
	}
}

// Handle returns the command for msg on the given issue, which for some keys
// opens a modal. boardID is the board the issue is shown on, or zero when it
// isn't on one. It returns nil for keys that aren't actions.
func (a IssueActions) Handle(msg tea.KeyPressMsg, iss jira.Issue, boardID int) tea.Cmd {
	b := a.backend
	switch {
	case key.Matches(msg, keys.Get().View):
		return a.View(iss, boardID)
	case key.Matches(msg, keys.Get().Comments):
		return modal.Open(issuecomments.New(b, iss.Key, a.MD))
	case key.Matches(msg, keys.Get().Move):
		return modal.Open(issuemove.New(b, iss))
	case key.Matches(msg, keys.Get().Assign):
		return modal.Open(issueassign.New(b, iss))
	case key.Matches(msg, keys.Get().Edit):
		return modal.Open(issueedit.New(b, iss))
	case key.Matches(msg, keys.Get().Yank):
		return a.Yank(iss.Key)
	case key.Matches(msg, keys.Get().Open):
		return a.Open(iss.Key)
	}
	return nil
}

// Yank copies the URL of the issue with issueKey.
func (a IssueActions) Yank(issueKey string) tea.Cmd {
	return runAction(a.CopyText, a.backend.IssueURL(issueKey), "Copied URL for "+issueKey, "copying URL")
}

// Open opens the issue with issueKey in the browser.
func (a IssueActions) Open(issueKey string) tea.Cmd {
	return runAction(a.OpenURL, a.backend.IssueURL(issueKey), "Opened "+issueKey, "opening browser")
}

// Modal handles the URL actions a modal asks for. It returns nil for any other
// message.
func (a IssueActions) Modal(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tuimsg.YankIssueURL:
		return a.Yank(msg.Key)
	case tuimsg.OpenIssue:
		return a.Open(msg.Key)
	}
	return nil
}

// View opens the issue in view mode, with the extra fields of board boardID.
func (a IssueActions) View(iss jira.Issue, boardID int) tea.Cmd {
	return modal.Open(issuedetail.New(a.backend, iss.Key, boardID, a.MD))
}

// runAction calls fn with url off the update loop and reports the outcome.
func runAction(fn func(string) error, url, status, doing string) tea.Cmd {
	return func() tea.Msg {
		if err := fn(url); err != nil {
			return ActionDoneMsg{err: fmt.Errorf("%s: %w", doing, err)}
		}
		return ActionDoneMsg{status: status}
	}
}
