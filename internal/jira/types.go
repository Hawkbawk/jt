// Package jira adapts jira-cli's client to the data jt displays.
package jira

import (
	"fmt"
	"slices"
)

// Project is a Jira project.
type Project struct {
	Key  string
	Name string
}

// Issue is the summary of an issue shown on a board card.
type Issue struct {
	Key      string
	Summary  string
	StatusID string
	Status   string
	// Assignee is the zero Option when nobody is assigned. The ID is their
	// account ID, which identifies them in JQL.
	Assignee Option
	Type     string
	Priority string
	// Extra holds the board's extra fields in the board's order, one entry per
	// field loaded. A field this issue hasn't set has an empty Value.
	// The extra fields contained here depend on the board
	// this issue is being viewed from and the user config.
	Extra []ExtraValue
}

// ExtraValue is the text value of one of a board's extra fields on an issue.
type ExtraValue struct {
	Name  string
	Value string
}

// String shows the value as "name: value", or as nothing when it's unset.
func (e ExtraValue) String() string {
	if e.Value == "" {
		return ""
	}
	return e.Name + ": " + e.Value
}

// IssueType is a kind of issue that can be created in a project.
type IssueType struct {
	ID   string
	Name string
}

// BoardSummary is a board as listed for a project, without its issues.
type BoardSummary struct {
	ID   int
	Name string
	Type string
}

// Column is a board column and the issues whose status maps to it.
type Column struct {
	Name      string
	StatusIDs []string
	Issues    []Issue
}

// Board is a Jira agile board with its columns populated.
type Board struct {
	ID      int
	Name    string
	Type    string
	Project string
	Columns []Column
	// ExtraFields is how many extra fields the board's cards show.
	ExtraFields int
	// Warnings are problems with the board's settings, such as extra fields jt
	// can't show.
	Warnings []string
	// QuickFilters are the board's configured quick filters. Assignees has one
	// filter per person on the loaded issues.
	QuickFilters []Filter
	Assignees    []Filter
}

// Filter narrows a board to the issues matching JQL.
type Filter struct {
	Name       string
	JQL        string
	AssigneeID string
}

// Comment is a single issue comment rendered as markdown.
type Comment struct {
	Author  string
	Created string
	Edited  bool
	Body    string
}

// CommentList is an issue's comments, newest first.
type CommentList struct {
	Items []Comment
	// Total is how many comments the issue has, which can be more than the
	// Items loaded.
	Total int
}

// Parent is the issue another issue sits under, such as its epic. URL opens it
// in the browser.
type Parent struct {
	Key     string
	Summary string
	URL     string
}

// IssueDetail is the full view of an issue.
type IssueDetail struct {
	Issue
	Description string
	Reporter    string
	// Parent is the zero Parent when the issue has none.
	Parent  Parent
	Labels  []string
	Created string
	Updated string
}

// Transition is a workflow transition available for an issue.
type Transition struct {
	ID   string
	Name string
	To   string
}

// FieldKind is how an editable field's value is entered.
type FieldKind int

// The field kinds jt can edit.
const (
	FieldText FieldKind = iota
	FieldTextArea
	FieldNumber
	FieldDate
	FieldDateTime
	FieldSelect
	FieldMultiSelect
	// FieldLabels holds free-form words rather than options.
	FieldLabels
	// FieldUser and FieldMultiUser pick people. Their options aren't known up
	// front, so they are searched for and Options is empty.
	FieldUser
	FieldMultiUser
	// FieldSprint picks the sprint an issue is in. Like a select, it holds one
	// option, but its options are the board's open sprints and it's saved by
	// sprint ID.
	FieldSprint
)

// Option is one of a select field's allowed values, or a person for user
// fields, where ID is the account ID.
type Option struct {
	ID   string
	Name string
}

// IndexID finds the option with id in opts, or -1 when none has it.
func IndexID(opts []Option, id string) int {
	return slices.IndexFunc(opts, func(o Option) bool { return o.ID == id })
}

// Names lists the names of opts.
func Names(opts []Option) []string {
	names := make([]string, len(opts))
	for i, o := range opts {
		names[i] = o.Name
	}
	return names
}

// IssueField is a field that can be edited on an issue, with its current value.
// Text holds the value of text, number and date kinds. Chosen holds the
// options picked for select and user kinds, or the labels of a labels field,
// each label being both the ID and name of its option.
type IssueField struct {
	ID       string
	Name     string
	Kind     FieldKind
	Required bool
	Options  []Option
	Text     string
	Chosen   []Option
}

// Label describes the transition as a menu entry.
func (t Transition) Label() string {
	if t.To == "" || t.To == t.Name {
		return "Move to " + t.Name
	}
	return fmt.Sprintf("Move to %s (%s)", t.To, t.Name)
}
