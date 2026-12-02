package jira

import (
	"encoding/json"
	"reflect"
	"testing"
)

func siteFields(t *testing.T) []siteField {
	t.Helper()
	var fields []siteField
	err := json.Unmarshal([]byte(`[
		{"id": "customfield_1", "name": "Team", "schema": {"type": "option"}},
		{"id": "customfield_2", "name": "Team", "schema": {"type": "string"}},
		{"id": "customfield_3", "name": "Reviewers", "schema": {"type": "array", "items": "user"}},
		{"id": "customfield_4", "name": "Notes", "schema": {"type": "string"}},
		{"id": "customfield_5", "name": "Time to resolution", "schema": {"type": "sd-servicelevelagreement"}},
		{"id": "customfield_6", "name": "Points", "schema": {"type": "number"}},
		{"id": "customfield_7", "name": "Started", "schema": {"type": "datetime"}},
		{"id": "parent", "name": "Parent", "schema": null},
		{"id": "labels", "name": "Labels", "schema": {"type": "array", "items": "string"}}
	]`), &fields)
	if err != nil {
		t.Fatal(err)
	}
	return fields
}

func TestResolveCardFields(t *testing.T) {
	fields := siteFields(t)
	got := resolveCardFields([]string{"missing", "time to resolution", "team", "Reviewers", "Notes", "Points"}, fields)
	var ids []string
	for _, f := range got {
		ids = append(ids, f.id)
	}
	// Unknown and unshowable names are skipped, the first Team wins, and only
	// three are kept.
	if want := []string{"customfield_1", "customfield_3", "customfield_4"}; !reflect.DeepEqual(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}
}

func TestDecodeBoardIssueReadsCardFields(t *testing.T) {
	fields := siteFields(t)
	raw := json.RawMessage(`{"key": "A-1", "fields": {
		"summary": "Do it", "status": {"id": "3", "name": "In Progress"},
		"customfield_1": {"value": "Blue", "id": "10"},
		"customfield_3": [{"displayName": "Sam Example"}, {"displayName": "Alex Sample"}],
		"customfield_4": "\n  First line\nsecond",
		"customfield_6": 2.5,
		"customfield_7": null,
		"parent": {"key": "A-0", "fields": {"summary": "The epic"}},
		"labels": ["one", "two"]}}`)

	var extra []cardField
	for _, names := range [][]string{{"Team", "Reviewers", "Notes"}, {"Points", "Started"}, {"Parent", "Labels"}} {
		extra = append(extra, resolveCardFields(names, fields)...)
	}
	iss, err := decodeBoardIssue(raw, extra)
	if err != nil {
		t.Fatal(err)
	}
	want := []ExtraField{
		{"Team", "Blue"},
		{"Reviewers", "Sam Example, Alex Sample"},
		{"Notes", "First line"},
		{"Points", "2.5"},
		{"Started", ""},
		{"Parent", "The epic"},
		{"Labels", "one, two"},
	}
	if iss.Key != "A-1" || iss.StatusID != "3" || !reflect.DeepEqual(iss.Extra, want) {
		t.Errorf("issue = %+v", iss)
	}
}
