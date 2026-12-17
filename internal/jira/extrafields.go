package jira

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// MaxExtraFields caps how many extra fields a board's cards show. The issue
// view shows all of them.
const MaxExtraFields = 2

// siteField is a field defined on the Jira site. Schema is nil for a few
// system fields, such as parent.
type siteField struct {
	ID     string       `json:"id"`
	Name   string       `json:"name"`
	Schema *fieldSchema `json:"schema"`
}

// extraField is an extra field shown on a board's cards, with how to turn its
// value into text.
type extraField struct {
	id, name string
	format   func(json.RawMessage) string
}

// extraFields resolves the field names set for a board to the fields jt can
// show, with warnings about names it can't. The site's fields are fetched
// once, and only when a board has names set. A board's warnings are returned
// once per session.
func (c *Client) extraFields(boardID int) ([]extraField, []string, error) {
	c.mu.Lock()
	names := c.cfg.ExtraFields[boardID]
	fields := c.siteFields
	c.mu.Unlock()
	if len(names) == 0 {
		return nil, nil, nil
	}
	if fields == nil {
		if err := c.getJSON(c.jc.Get, "/field", &fields); err != nil {
			return nil, nil, err
		}
		c.mu.Lock()
		c.siteFields = fields
		c.mu.Unlock()
	}
	resolved, warnings := resolveExtraFields(names, fields)

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.warnedBoards[boardID] {
		warnings = nil
	} else if len(warnings) > 0 {
		if c.warnedBoards == nil {
			c.warnedBoards = map[int]bool{}
		}
		c.warnedBoards[boardID] = true
	}
	return resolved, warnings, nil
}

// resolveExtraFields matches each name to the first field with that name,
// ignoring case. Names that match no field and fields jt can't show are left
// out, each with a warning.
func resolveExtraFields(names []string, fields []siteField) ([]extraField, []string) {
	var out []extraField
	var warnings []string
	for _, name := range names {
		i := slices.IndexFunc(fields, func(f siteField) bool { return strings.EqualFold(f.Name, name) })
		if i < 0 {
			warnings = append(warnings, fmt.Sprintf("No field named %q.", name))
			continue
		}
		f := fields[i]
		format := extraFormat(f.ID, f.Schema)
		if format == nil {
			warnings = append(warnings, fmt.Sprintf("Can't show %q because its type isn't supported.", name))
			continue
		}
		out = append(out, extraField{id: f.ID, name: f.Name, format: format})
	}
	return out, warnings
}

// extraFormat returns how to show a field's value on a card, or nil when jt
// can't show its type.
func extraFormat(id string, s *fieldSchema) func(json.RawMessage) string {
	if id == "parent" {
		return decoded(parentSummary)
	}
	if s == nil {
		return nil
	}
	switch s.Type {
	case "string", "date":
		return decoded(firstLine)
	case "datetime":
		return decoded(formatTime)
	case "number":
		return decoded(number)
	case "user":
		return decoded(userName)
	case "option", "priority", "resolution", "version", "component":
		return decoded(optionName)
	case "array":
		switch s.Items {
		case "string":
			return joined(strings.TrimSpace)
		case "user":
			return joined(userName)
		case "option", "version", "component":
			return joined(optionName)
		case "json":
			if s.Custom == sprintFieldType {
				return decoded(sprintNames)
			}
		}
	}
	return nil
}

// decoded reads a value as T and shows it. Missing values and ones that
// aren't a T show as empty.
func decoded[T any](show func(T) string) func(json.RawMessage) string {
	return func(raw json.RawMessage) string {
		var v T
		if json.Unmarshal(raw, &v) != nil {
			return ""
		}
		return show(v)
	}
}

// joined reads a list of T and shows the values separated by commas.
func joined[T any](show func(T) string) func(json.RawMessage) string {
	return decoded(func(vs []T) string {
		out := make([]string, 0, len(vs))
		for _, v := range vs {
			if s := show(v); s != "" {
				out = append(out, s)
			}
		}
		return strings.Join(out, ", ")
	})
}

func firstLine(s string) string {
	for l := range strings.Lines(s) {
		if l = strings.TrimSpace(l); l != "" {
			return l
		}
	}
	return ""
}

func number(n *float64) string {
	if n == nil {
		return ""
	}
	return strconv.FormatFloat(*n, 'f', -1, 64)
}

// sprintFieldType is the custom type of Jira Software's Sprint field.
const sprintFieldType = "com.pyxis.greenhopper.jira:gh-sprint"

// sprintValue is a sprint as the Sprint field holds it.
type sprintValue struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	State string `json:"state"`
}

func (s sprintValue) option() Option { return Option{ID: strconv.Itoa(s.ID), Name: s.Name} }

// openSprints are the sprints that haven't closed, which are the ones an issue
// is in now. An issue also keeps the finished sprints it was carried over from.
func openSprints(sprints []sprintValue) []sprintValue {
	return slices.DeleteFunc(slices.Clone(sprints), func(s sprintValue) bool { return s.State == "closed" || s.Name == "" })
}

// sprintNames shows the sprints an issue is in now. An issue in none shows the
// latest sprint it was in.
func sprintNames(sprints []sprintValue) string {
	open := openSprints(sprints)
	if len(open) == 0 && len(sprints) > 0 {
		open = sprints[len(sprints)-1:]
	}
	names := make([]string, len(open))
	for i, s := range open {
		names[i] = s.Name
	}
	return strings.Join(names, ", ")
}

func userName(u userValue) string { return u.DisplayName }

type parentValue struct {
	Key    string `json:"key"`
	Fields struct {
		Summary string `json:"summary"`
	} `json:"fields"`
}

func parentSummary(p parentValue) string { return p.Fields.Summary }
func optionName(v optionValue) string    { return v.option().Name }

// extraValues reads the value of each extra field, in order. A field the issue
// hasn't set keeps its place with an empty Value.
func extraValues(fields map[string]json.RawMessage, extra []extraField) []ExtraValue {
	out := make([]ExtraValue, len(extra))
	for i, cf := range extra {
		out[i] = ExtraValue{Name: cf.name, Value: cf.format(fields[cf.id])}
	}
	return out
}

// decodeBoardIssue reads an issue and the values of the board's extra fields
// it has set.
func decodeBoardIssue(raw json.RawMessage, extra []extraField) (Issue, error) {
	var f issueFields
	if err := json.Unmarshal(raw, &f); err != nil {
		return Issue{}, err
	}
	iss := f.toIssue()
	if len(extra) == 0 {
		return iss, nil
	}
	var values struct {
		Fields map[string]json.RawMessage `json:"fields"`
	}
	if err := json.Unmarshal(raw, &values); err != nil {
		return Issue{}, err
	}
	iss.Extra = extraValues(values.Fields, extra)
	return iss, nil
}
