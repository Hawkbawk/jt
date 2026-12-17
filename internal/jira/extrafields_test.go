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
		{"id": "customfield_8", "name": "Sprint", "schema": {"type": "array", "items": "json", "custom": "com.pyxis.greenhopper.jira:gh-sprint"}},
		{"id": "parent", "name": "Parent", "schema": null},
		{"id": "labels", "name": "Labels", "schema": {"type": "array", "items": "string"}}
	]`), &fields)
	if err != nil {
		t.Fatal(err)
	}
	return fields
}

func TestResolveExtraFields(t *testing.T) {
	fields := siteFields(t)
	got, warnings := resolveExtraFields([]string{"missing", "time to resolution", "team", "Reviewers", "Notes", "Points"}, fields)
	var ids []string
	for _, f := range got {
		ids = append(ids, f.id)
	}
	// Unknown and unshowable names are skipped and the first Team wins.
	if want := []string{"customfield_1", "customfield_3", "customfield_4", "customfield_6"}; !reflect.DeepEqual(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}
	wantWarnings := []string{
		`No field named "missing".`,
		`Can't show "time to resolution" because its type isn't supported.`,
	}
	if !reflect.DeepEqual(warnings, wantWarnings) {
		t.Errorf("warnings = %q, want %q", warnings, wantWarnings)
	}
}

func TestDecodeBoardIssueReadsExtraFields(t *testing.T) {
	fields := siteFields(t)
	raw := json.RawMessage(`{"key": "A-1", "fields": {
		"summary": "Do it", "status": {"id": "3", "name": "In Progress"},
		"customfield_1": {"value": "Blue", "id": "10"},
		"customfield_3": [{"displayName": "Sam Example"}, {"displayName": "Alex Sample"}],
		"customfield_7": null}}`)

	tests := []struct {
		names []string
		want  []ExtraValue
	}{
		{[]string{"Team", "Reviewers"}, []ExtraValue{{"Team", "Blue"}, {"Reviewers", "Sam Example, Alex Sample"}}},
		// An unset field keeps its place.
		{[]string{"Started", "Reviewers"}, []ExtraValue{{"Started", ""}, {"Reviewers", "Sam Example, Alex Sample"}}},
		{[]string{"Team"}, []ExtraValue{{"Team", "Blue"}}},
	}
	for _, tt := range tests {
		iss, err := decodeBoardIssue(raw, resolvedExtraFields(tt.names, fields))
		if err != nil {
			t.Fatal(err)
		}
		if iss.Key != "A-1" || iss.StatusID != "3" || !reflect.DeepEqual(iss.Extra, tt.want) {
			t.Errorf("%v: issue = %+v", tt.names, iss)
		}
	}
}

func TestSprintExtraField(t *testing.T) {
	fields := siteFields(t)
	tests := []struct{ name, value, want string }{
		{"open sprints only", `[{"name": "S1", "state": "closed"}, {"name": "S2", "state": "active"}, {"name": "S3", "state": "future"}]`, "S2, S3"},
		{"all closed", `[{"name": "S1", "state": "closed"}, {"name": "S2", "state": "closed"}]`, "S2"},
		{"none", `[]`, ""},
		{"unset", `null`, ""},
	}
	for _, tt := range tests {
		raw := json.RawMessage(`{"key": "A-1", "fields": {"summary": "x", "status": {"id": "3"}, "customfield_8": ` + tt.value + `}}`)
		iss, err := decodeBoardIssue(raw, resolvedExtraFields([]string{"Sprint"}, fields))
		if err != nil {
			t.Fatal(err)
		}
		if want := []ExtraValue{{"Sprint", tt.want}}; !reflect.DeepEqual(iss.Extra, want) {
			t.Errorf("%s: extra = %v, want %v", tt.name, iss.Extra, want)
		}
	}
}

func TestSprintFieldEditsBySprintID(t *testing.T) {
	meta := map[string]fieldMeta{"customfield_8": {Name: "Sprint", Schema: fieldSchema{Type: "array", Items: "json", Custom: sprintFieldType}}}
	got := editFields(meta, map[string]json.RawMessage{"customfield_8": json.RawMessage(`[{"id": 1, "name": "Old", "state": "closed"}, {"id": 7, "name": "Now", "state": "active"}]`)})
	if len(got) != 1 || got[0].Kind != FieldSprint || !reflect.DeepEqual(got[0].Chosen, []Option{{ID: "7", Name: "Now"}}) {
		t.Fatalf("fields = %+v", got)
	}
	payload, err := editPayload([]IssueField{{ID: "customfield_8", Kind: FieldSprint, Chosen: []Option{{ID: "9", Name: "Next"}}}})
	if err != nil || payload["customfield_8"] != 9 {
		t.Errorf("payload = %v, err %v", payload, err)
	}
	payload, _ = editPayload([]IssueField{{ID: "customfield_8", Kind: FieldSprint}})
	if v, ok := payload["customfield_8"]; !ok || v != nil {
		t.Errorf("clearing should send null, got %v", payload)
	}
}

func resolvedExtraFields(names []string, fields []siteField) []extraField {
	got, _ := resolveExtraFields(names, fields)
	return got
}
