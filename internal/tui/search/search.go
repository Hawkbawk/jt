// Package search is the search screen: a huh form for a search box, optional
// filters or JQL, and the table of the issues they find.
package search

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"

	"github.com/hawkbawk/jt/internal/components/commandpicker"
	"github.com/hawkbawk/jt/internal/components/issuecreate"
	"github.com/hawkbawk/jt/internal/components/projectpicker"
	"github.com/hawkbawk/jt/internal/components/themepicker"
	"github.com/hawkbawk/jt/internal/config"
	"github.com/hawkbawk/jt/internal/jira"
	"github.com/hawkbawk/jt/internal/keys"
	"github.com/hawkbawk/jt/internal/styles"
	"github.com/hawkbawk/jt/internal/tui/modal"
	"github.com/hawkbawk/jt/internal/tui/screen"
	"github.com/hawkbawk/jt/internal/tui/tuimsg"
)

// Backend is the Jira functionality the search screen depends on.
type Backend interface {
	screen.IssueBackend
	DefaultProject() string
	Projects() ([]jira.Project, error)
	IssueTypes() ([]string, error)
	Search(jql string) ([]jira.Issue, error)
}

type issueTypesLoadedMsg struct {
	types []string
	err   error
}

func loadIssueTypes(b Backend) tea.Cmd {
	return func() tea.Msg {
		ts, err := b.IssueTypes()
		return issueTypesLoadedMsg{types: ts, err: err}
	}
}

// Model is the search screen: a huh form, the results table and the
// board's issue modals. Only one search runs at a time.
type Model struct {
	screen.Layout
	backend  Backend
	form     *searchForm
	actions  screen.IssueActions
	results  resultList
	commands []config.Command
	keys     searchKeyMap

	// inResults is whether the table rather than the form has focus.
	inResults bool
	searched  bool
	searching bool
	searchErr error
	lastJQL   string
	// refocus is where to put the results cursor after the next search, set
	// when an edit reruns it.
	refocus *resultCursor
}

// New builds the search screen with the backend's default project selected.
func New(backend Backend, settings screen.Settings, commands ...config.Command) Model {
	m := Model{
		Layout:   screen.NewLayout(settings),
		backend:  backend,
		form:     newSearchForm(backend.DefaultProject()),
		actions:  screen.NewIssueActions(backend),
		commands: commands,
		keys:     newSearchKeys(),
	}
	m.results.set(nil)
	return m
}

// WithWarning shows text in the status line until the next action replaces it.
func (m Model) WithWarning(text string) Model {
	m.Status = styles.Warn().Render(text)
	return m
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	return tea.Batch(loadIssueTypes(m.backend), projectpicker.Load(m.backend), m.form.form.Init())
}

func (m Model) busy() bool { return m.searching }

func (m *Model) restyle() tea.Cmd {
	m.Restyle()
	m.form.restyle()
	m.results.restyle()
	return m.form.update(nil)
}

func (m Model) resultsFocused() bool { return m.inResults && m.searched }

// mainHeight is the height left for the form and the results table with its
// title, after the message under them.
func (m Model) mainHeight() int {
	h := m.BodyHeight(m.helpView())
	if m.resultsMessage() != "" {
		h--
	}
	return max(0, h)
}

// formHeight is all of the body until there are results to share it with.
func (m Model) formHeight() int {
	if !m.searched {
		return m.mainHeight()
	}
	return min(m.form.maxHeight(), m.mainHeight()/2)
}

// fit sizes the form and the table to the body.
func (m *Model) fit() {
	w, formH := max(0, m.Width-2), m.formHeight()
	m.form.resize(w, formH)
	m.results.resize(w, m.mainHeight()-formH-1)
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if cmd, status, handled := commandpicker.Handle(m.backend, msg); handled {
		return m, m.CommandStatus(msg, status, cmd)
	}
	if k, ok := msg.(tea.KeyPressMsg); ok {
		return m.handleKey(k)
	}
	wasOpen := m.Modal.IsOpen()
	if m.Modal.Routes(msg) {
		cmd := m.UpdateModal(msg)
		if m.Modal.IsOpen() != wasOpen {
			m.fit()
		}
		return m, cmd
	}
	switch msg := msg.(type) {
	case issuecreate.Created:
		notify := m.Notify(msg.Status(), screen.StatusTime)
		if m.lastJQL == "" || m.searching {
			return m, notify
		}
		m.refocus = &resultCursor{key: msg.IssueKey(), index: m.results.table.GetHighlightedRowIndex()}
		return m, tea.Batch(notify, m.search(m.lastJQL))

	case tuimsg.Finished:
		notify := m.Notify(msg.Status(), screen.StatusTime)
		m.refocus = &resultCursor{key: msg.IssueKey(), index: m.results.table.GetHighlightedRowIndex()}
		return m, tea.Batch(notify, m.search(m.lastJQL))

	case tea.WindowSizeMsg:
		modalCmd := m.Resize(msg, m.helpView())
		m.fit()
		return m, tea.Batch(modalCmd, m.form.update(msg))

	case tuimsg.ThemeChanged:
		cmd := m.restyle()
		return m, tea.Batch(cmd, m.UpdateModal(msg))

	case themepicker.SelectedMsg:
		cmd := m.SelectTheme(msg)
		cmd = tea.Batch(cmd, m.restyle())
		return m, cmd

	case screen.ThemeSavedMsg:
		return m, m.OnThemeSaved(msg)

	case screen.StatusExpiredMsg:
		m.ExpireStatus(msg)
		return m, nil

	case spinner.TickMsg:
		return m, m.Tick(msg, m.busy())

	case issueTypesLoadedMsg:
		if msg.err != nil {
			return m, m.Notify(styles.Error().Render("loading issue types: "+msg.err.Error()), screen.StatusTime)
		}
		m.form.setIssueTypes(msg.types)
		cmd := m.form.update(nil)
		return m, cmd

	case projectpicker.LoadedMsg:
		if msg.Err != nil {
			return m, m.Notify(styles.Error().Render("loading projects: "+msg.Err.Error()), screen.StatusTime)
		}
		m.form.setProjects(msg.Projects)
		cmd := m.form.update(nil)
		return m, cmd

	case searchLoadedMsg:
		m.applyResults(msg)
		return m, nil

	case tuimsg.YankIssueURL, tuimsg.OpenIssue:
		return m, m.actions.Modal(msg)

	case screen.ActionDoneMsg:
		return m, m.Notify(msg.Display(), screen.StatusTime)
	}
	// What's left may be a result the program sends straight to the screen, such
	// as the editor a form ran, so the open modal gets to see it too.
	cmd := m.updateForm(msg)
	return m, tea.Batch(cmd, m.UpdateModal(msg))
}

func (m Model) currentJQL() (string, error) {
	if m.form.advanced {
		jql := strings.TrimSpace(m.form.jql)
		return jql, requireJQL(jql)
	}
	q, err := m.form.query(m.form.now())
	if err != nil {
		return "", err
	}
	return q.String(), nil
}

// sendKey searches from anywhere in the form. Pressing enter first makes huh
// validate the focused field, which then shows its own error and blocks the search.
func (m *Model) sendKey() tea.Cmd {
	if m.searching {
		return nil
	}
	if m.resultsFocused() {
		return m.submit()
	}
	cmd := m.form.update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.form.form.GetFocusedField().Error() != nil {
		return cmd
	}
	return tea.Batch(cmd, m.submit())
}

// submit searches unless a search is already running, or the entered values
// don't make a query.
func (m *Model) submit() tea.Cmd {
	if m.searching {
		return nil
	}
	jql, err := m.currentJQL()
	if err != nil {
		return m.Notify(styles.Error().Render(err.Error()), screen.StatusTime)
	}
	m.Status = ""
	return m.search(jql)
}

func (m *Model) search(jql string) tea.Cmd {
	m.searching, m.searchErr, m.lastJQL = true, nil, jql
	return m.RunWithSpinner(runSearch(m.backend, jql))
}

func (m *Model) applyResults(msg searchLoadedMsg) {
	m.searching, m.searched, m.searchErr = false, true, msg.err
	if msg.err != nil {
		m.results.set(nil)
	} else {
		m.results.set(msg.issues)
		if m.refocus != nil {
			m.results.restore(m.refocus.key, m.refocus.index)
		}
	}
	m.refocus = nil
	m.focusResults()
	m.fit()
}

func (m Model) resultsMessage() string {
	switch {
	case m.searchErr != nil:
		return "Error: " + m.searchErr.Error()
	case m.searched && len(m.results.issues) == 0:
		return "No issues found."
	}
	return ""
}

func (m *Model) focusResults() {
	m.inResults = true
	m.form.form.GetFocusedField().Blur()
}

func (m *Model) focusForm() tea.Cmd {
	m.inResults = false
	m.CollapseHelp()
	m.fit()
	return m.form.form.GetFocusedField().Focus()
}

func (m *Model) toggleMode() tea.Cmd {
	m.form.advanced = !m.form.advanced
	if m.form.advanced && strings.TrimSpace(m.form.jql) == "" {
		if q, err := m.form.query(m.form.now()); err == nil {
			m.form.jql = q.String()
		}
	}
	m.inResults = false
	cmd := m.form.build()
	m.fit()
	return cmd
}

func (m *Model) toggleFilters() tea.Cmd {
	m.form.filters = !m.form.filters
	m.inResults = false
	cmd := m.form.build()
	m.fit()
	return cmd
}

func (m Model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if consumed, quit := m.Quit.Handle(msg); consumed {
		if quit {
			return m, tea.Quit
		}
		return m, nil
	}
	if m.Modal.Captures(msg) {
		return m, m.UpdateModal(msg)
	}
	switch {
	case key.Matches(msg, keys.Get().SwitchMode):
		cmd := m.toggleMode()
		return m, cmd
	case !m.form.advanced && key.Matches(msg, keys.Get().ShowFilters):
		cmd := m.toggleFilters()
		return m, cmd
	case m.searched && !m.inResults && key.Matches(msg, keys.Get().NextTab) && m.form.onLastField():
		m.focusResults()
		return m, nil
	case key.Matches(msg, keys.Get().FocusResults) && m.searched:
		if m.inResults {
			cmd := m.focusForm()
			return m, cmd
		}
		m.focusResults()
		return m, nil
	case key.Matches(msg, keys.Get().Send):
		cmd := m.sendKey()
		return m, cmd
	case m.resultsFocused():
		return m.handleResultsKey(msg)
	}
	cmd := m.updateForm(msg)
	return m, cmd
}

// updateForm lets huh handle msg. Once huh finishes the form, it searches and
// starts over.
func (m *Model) updateForm(msg tea.Msg) tea.Cmd {
	cmd := m.form.update(msg)
	if m.form.form.State == huh.StateNormal {
		return cmd
	}
	cmd = tea.Batch(cmd, m.form.build())
	m.fit()
	cmd = tea.Batch(cmd, m.submit())
	return cmd
}

func (m Model) handleResultsKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.DismissHelp(msg) {
		m.fit()
		return m, nil
	}
	switch {
	case key.Matches(msg, keys.Get().Quit):
		return m, tea.Quit
	case key.Matches(msg, keys.Get().Help):
		m.ToggleHelp()
		m.fit()
		return m, nil
	case key.Matches(msg, keys.Get().Back, keys.Get().NextTab):
		cmd := m.focusForm()
		return m, cmd
	case key.Matches(msg, keys.Get().Top, keys.Get().Bottom):
		m.results.move(key.Matches(msg, keys.Get().Bottom))
		return m, nil
	case key.Matches(msg, keys.Get().Refresh):
		if m.lastJQL == "" || m.searching {
			return m, nil
		}
		m.Status = ""
		cmd := m.search(m.lastJQL)
		return m, cmd
	case key.Matches(msg, keys.Get().Theme):
		return m, modal.Open(themepicker.New())
	case key.Matches(msg, keys.Get().Create):
		return m, modal.Open(issuecreate.New(m.backend, m.backend.DefaultProject()))
	}
	// Edits search again, which would race a search that's still running.
	if sel := m.results.selected(); sel != nil && !m.searching {
		if key.Matches(msg, keys.Get().Commands) {
			project, _, _ := strings.Cut(sel.Key, "-")
			return m, modal.Open(commandpicker.New(m.commands, *sel, project, ""))
		}
		if key.Matches(msg, keys.Get().Accept) {
			msg = tea.KeyPressMsg{Code: 'v', Text: "v"}
		}
		if cmd := m.actions.Handle(msg, *sel, 0); cmd != nil {
			return m, cmd
		}
	}
	cmd := m.results.update(msg)
	return m, cmd
}

// View implements tea.Model.
func (m Model) View() tea.View { return m.WithView(m.render()) }

func (m Model) bodyView() string {
	h := m.formHeight()
	box := lipgloss.NewStyle().Height(h).MaxHeight(h)
	parts := []string{box.Render(m.form.form.View())}
	if m.searched {
		title := styles.Title().Render(fmt.Sprintf("Results (%d)", len(m.results.issues)))
		parts = append(parts, title, m.results.view())
	}
	if msg := m.resultsMessage(); msg != "" {
		parts = append(parts, styles.Dim().Render(msg))
	}
	return lipgloss.NewStyle().Padding(0, 1).Width(m.Width).MaxWidth(m.Width).
		Height(m.BodyHeight(m.helpView())).MaxHeight(m.BodyHeight(m.helpView())).Render(lipgloss.JoinVertical(lipgloss.Left, parts...))
}

func (m Model) helpView() searchKeyMap {
	km := m.keys
	km.results = m.resultsFocused()
	km.searched, km.advanced = m.searched, m.form.advanced
	if !km.results {
		km.form = m.form.form.KeyBinds()
	}
	return km
}

func (m Model) render() string {
	if m.Width == 0 {
		return ""
	}
	body := m.bodyView()
	body = m.Modal.Overlay(body)
	mode := "basic"
	switch {
	case m.form.advanced:
		mode = "advanced"
	case m.form.filters:
		mode = "filters"
	}
	parts := []string{"search", styles.Dim().Render(mode)}
	if m.searching {
		parts = append(parts, m.Spinner.View()+" Searching…")
	}
	content := lipgloss.JoinVertical(lipgloss.Left, m.HeaderView(parts), body, m.FooterView(m.helpView()))
	return lipgloss.NewStyle().MaxWidth(m.Width).MaxHeight(m.Height).Render(content)
}
