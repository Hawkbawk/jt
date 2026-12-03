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
	// two are kept.
	if want := []string{"customfield_1", "customfield_3"}; !reflect.DeepEqual(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}
}

func TestDecodeBoardIssueReadsCardFields(t *testing.T) {
	fields := siteFields(t)
	raw := json.RawMessage(`{"key": "A-1", "fields": {
		"summary": "Do it", "status": {"id": "3", "name": "In Progress"},
		"customfield_1": {"value": "Blue", "id": "10"},
		"customfield_3": [{"displayName": "Sam Example"}, {"displayName": "Alex Sample"}],
		"customfield_7": null}}`)

	tests := []struct {
		names []string
		want  [MaxCardFields]string
	}{
		{[]string{"Team", "Reviewers"}, [2]string{"Team: Blue", "Reviewers: Sam Example, Alex Sample"}},
		// An unset field keeps its place.
		{[]string{"Started", "Reviewers"}, [2]string{"", "Reviewers: Sam Example, Alex Sample"}},
		{[]string{"Team"}, [2]string{"Team: Blue", ""}},
	}
	for _, tt := range tests {
		iss, err := decodeBoardIssue(raw, resolveCardFields(tt.names, fields))
		if err != nil {
			t.Fatal(err)
		}
		if iss.Key != "A-1" || iss.StatusID != "3" || iss.Extra != tt.want {
			t.Errorf("%v: issue = %+v", tt.names, iss)
		}
	}
}
