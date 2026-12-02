package jira

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
)

// maxCardFields caps how many extra fields a board's cards show.
const maxCardFields = 3

// siteField is a field defined on the Jira site. Schema is nil for a few
// system fields, such as parent.
type siteField struct {
	ID     string       `json:"id"`
	Name   string       `json:"name"`
	Schema *fieldSchema `json:"schema"`
}

// cardField is an extra field shown on a board's cards, with how to turn its
// value into text.
type cardField struct {
	id, name string
	format   func(json.RawMessage) string
}

// cardFields resolves the field names set for a board to the fields jt can
// show. The site's fields are fetched once, and only when a board has names
// set.
func (c *Client) cardFields(boardID int) ([]cardField, error) {
	c.mu.Lock()
	names := c.cfg.CardFields[boardID]
	fields := c.siteFields
	c.mu.Unlock()
	if len(names) == 0 {
		return nil, nil
	}
	if fields == nil {
		if err := c.getJSON(c.jc.Get, "/field", &fields); err != nil {
			return nil, err
		}
		c.mu.Lock()
		c.siteFields = fields
		c.mu.Unlock()
	}
	return resolveCardFields(names, fields), nil
}

// resolveCardFields matches each name to the first field with that name,
// ignoring case. Unknown names and fields jt can't show are skipped, and at
// most maxCardFields are kept.
func resolveCardFields(names []string, fields []siteField) []cardField {
	var out []cardField
	for _, name := range names {
		i := slices.IndexFunc(fields, func(f siteField) bool { return strings.EqualFold(f.Name, name) })
		if i < 0 {
			continue
		}
		f := fields[i]
		if format := cardFormat(f.ID, f.Schema); format != nil {
			out = append(out, cardField{id: f.ID, name: f.Name, format: format})
		}
		if len(out) == maxCardFields {
			break
		}
	}
	return out
}

// cardFormat returns how to show a field's value on a card, or nil when jt
// can't show its type.
func cardFormat(id string, s *fieldSchema) func(json.RawMessage) string {
	if id == "parent" {
		return decoded(parentSummary)
	}
	if s == nil {
		return nil
	}
	switch s.Type {
	case "string":
		return decoded(firstLine)
	case "date":
		return decoded(strings.TrimSpace)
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

func userName(u userValue) string { return u.DisplayName }

type parentValue struct {
	Fields struct {
		Summary string `json:"summary"`
	} `json:"fields"`
}

func parentSummary(p parentValue) string { return p.Fields.Summary }

func optionName(v optionValue) string { return v.option().Name }

// decodeBoardIssue reads an issue and the values of the board's card fields.
// Every card field is kept, even when empty, so all of a board's issues have
// the same extra fields.
func decodeBoardIssue(raw json.RawMessage, extra []cardField) (Issue, error) {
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
	for _, cf := range extra {
		iss.Extra = append(iss.Extra, ExtraField{Name: cf.name, Value: cf.format(values.Fields[cf.id])})
	}
	return iss, nil
}
