package issueview

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/hawkbawk/jt/internal/jira"
	"github.com/hawkbawk/jt/internal/styles"
)

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

func field(label, value string) string {
	return styles.Dim().Render(label+": ") + orDash(value)
}

// parentField shows the parent's key as a terminal hyperlink to the issue,
// followed by its summary.
func parentField(p jira.Parent) string {
	key := p.Key
	if p.URL != "" {
		key = ansi.SetHyperlink(p.URL) + styles.Link().Render(key) + ansi.ResetHyperlink()
	}
	return field("Parent", key+" "+p.Summary)
}

// flow joins fields with sep and wraps them onto as few lines as fit width,
// breaking only between fields. A field wider than a line wraps on its own.
func flow(fields []string, sep string, width int) string {
	sepWidth := lipgloss.Width(sep)
	var b strings.Builder
	var lineWidth int
	for _, f := range fields {
		w := lipgloss.Width(f)
		switch {
		case b.Len() == 0:
		case lineWidth+sepWidth+w > width:
			b.WriteByte('\n')
			lineWidth = 0
		default:
			b.WriteString(sep)
			lineWidth += sepWidth
		}
		b.WriteString(f)
		lineWidth += w
	}
	return ansi.Wrap(b.String(), width, "")
}

func renderDetail(d *jira.IssueDetail, width int, md Markdown) string {
	var b strings.Builder
	b.WriteString(lipgloss.NewStyle().Bold(true).Width(width).Render(d.Summary))
	b.WriteString("\n\n")
	fields := []string{
		field("Type", d.Type), field("Status", d.Status), field("Priority", d.Priority),
		field("Assignee", d.Assignee.Name), field("Reporter", d.Reporter),
		field("Created", d.Created), field("Updated", d.Updated),
		field("Labels", strings.Join(d.Labels, ", ")),
	}
	if d.Parent.Key != "" {
		fields = append(fields, parentField(d.Parent))
	}
	for _, e := range d.Extra {
		if e.Value != "" {
			fields = append(fields, field(e.Name, e.Value))
		}
	}
	b.WriteString(flow(fields, styles.Dim().Render(" · "), width))
	b.WriteString("\n\n")

	if strings.TrimSpace(d.Description) == "" {
		b.WriteString(styles.Dim().Render("No description."))
	} else {
		b.WriteString(md(d.Description, width))
	}
	return b.String()
}

func renderComments(l *jira.CommentList, width int, md Markdown) string {
	if len(l.Items) == 0 {
		return styles.Dim().Render("No comments.")
	}
	sep := styles.Dim().Render(strings.Repeat("─", width))
	parts := make([]string, 0, len(l.Items))
	for _, c := range l.Items {
		meta := " · " + c.Created
		if c.Edited {
			meta += " · edited"
		}
		header := lipgloss.NewStyle().Bold(true).Render(orDash(c.Author)) + styles.Dim().Render(meta)
		parts = append(parts, header+"\n"+strings.TrimRight(md(c.Body, width), "\n"))
	}
	return strings.Join(parts, "\n"+sep+"\n")
}
