package jira

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/ankitpokhrel/jira-cli/pkg/adf"

	"github.com/hawkbawk/jt/internal/config"
)

func TestNewUsesSettingsAndToken(t *testing.T) {
	var gotPath, gotUser, gotPass string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if gotPath == "" {
			gotPath = r.URL.Path
		}
		gotUser, gotPass, _ = r.BasicAuth()
		if strings.HasSuffix(r.URL.Path, "/comment") {
			_, _ = w.Write([]byte(`{"comments": []}`))
			return
		}
		_, _ = w.Write([]byte(`{"key": "A-1", "fields": {}}`))
	}))
	defer ts.Close()

	c := New(config.Jira{Server: ts.URL, Login: "me@example.com", Project: "A", BoardID: 3}, "secret")
	if _, err := c.Issue("A-1", 0); err != nil {
		t.Fatal(err)
	}
	if gotPath != "/rest/api/3/issue/A-1" || gotUser != "me@example.com" || gotPass != "secret" {
		t.Errorf("path %q, auth %q:%q", gotPath, gotUser, gotPass)
	}
	if c.DefaultProject() != "A" || c.IssueURL("A-1") != ts.URL+"/browse/A-1" {
		t.Errorf("project %q, url %q", c.DefaultProject(), c.IssueURL("A-1"))
	}
}

func TestIssueFieldsToIssueHandlesNullFields(t *testing.T) {
	var f issueFields
	err := json.Unmarshal([]byte(`{"key": "A-1", "fields": {
		"summary": "Do it", "status": {"id": "3", "name": "In Progress"},
		"assignee": null, "issuetype": {"name": "Bug"}, "priority": null}}`), &f)
	if err != nil {
		t.Fatal(err)
	}
	got := f.toIssue()
	want := Issue{Key: "A-1", Summary: "Do it", StatusID: "3", Status: "In Progress", Type: "Bug"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
}

func TestToMarkdown(t *testing.T) {
	var doc *adf.ADF
	if err := json.Unmarshal([]byte(`{"version": 1, "type": "doc", "content": [
		{"type": "paragraph", "content": [{"type": "text", "text": "hello"}]}]}`), &doc); err != nil {
		t.Fatal(err)
	}
	if got := toMarkdown(doc, nil); !strings.Contains(got, "hello") {
		t.Errorf("ADF: %q", got)
	}
	if got := toMarkdown("*bold*", nil); !strings.Contains(got, "**bold**") {
		t.Errorf("wiki: %q", got)
	}
	if toMarkdown((*adf.ADF)(nil), nil) != "" || toMarkdown(nil, nil) != "" {
		t.Error("expected empty output for missing description")
	}
}

func TestFormatTime(t *testing.T) {
	if got := formatTime("not a time"); got != "not a time" {
		t.Errorf("got %q", got)
	}
	if got := formatTime("2026-10-14T15:00:51.588-0600"); len(got) != len(displayLayout) {
		t.Errorf("got %q", got)
	}
}

func TestFailedResponseErrorIsOneLine(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"errorMessages": ["Unbounded JQL queries are not allowed here."]}`))
	}))
	defer ts.Close()

	c := New(config.Jira{Server: ts.URL, Login: "me@example.com", Project: "A"}, "secret")
	_, err := c.Search("ORDER BY updated DESC")
	if err == nil || err.Error() != "Unbounded JQL queries are not allowed here." {
		t.Errorf("err = %q", err)
	}
}

func TestEditedAfter(t *testing.T) {
	const created = "2026-10-01T09:00:00.000+0000"
	tests := []struct {
		name, updated string
		want          bool
	}{
		{"same", created, false},
		{"within a second", "2026-10-01T09:00:00.400+0000", false},
		{"later", "2026-10-01T09:05:00.000+0000", true},
		{"unparsable", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := editedAfter(created, tt.updated); got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}
