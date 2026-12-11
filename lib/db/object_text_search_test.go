package db

import (
	"strings"
	"testing"
)

type textSearchTestObj struct{}

func (textSearchTestObj) DBKey() Key[string, string] { return Key[string, string]{} }

func textSearchCreateScript(t *testing.T, textSearch bool) string {
	t.Helper()
	setup := NewObjectSet[textSearchTestObj, string, string](Vault("test"))
	if textSearch {
		setup = setup.WithTextSearch()
	}
	os, ok := setup.(*objectSet[textSearchTestObj, string, string])
	if !ok {
		t.Fatalf("NewObjectSet did not return *objectSet")
	}
	return os.createScript("widget", "widget_history", "widget_lock")
}

// PostgreSQL 18 makes a generated column VIRTUAL unless it says STORED, and a
// virtual column cannot carry the GIN index Search relies on.
func Test_createScript_textSearchColumnIsStored(t *testing.T) {
	script := textSearchCreateScript(t, true)

	runtimeTable, _, found := strings.Cut(script, "\n);")
	if !found {
		t.Fatalf("no CREATE TABLE statement in script:\n%s", script)
	}
	const column = `"text_search" tsvector GENERATED ALWAYS AS (jsonb_to_tsvector('english', "object", '["all"]')) STORED`
	if !strings.Contains(runtimeTable, column) {
		t.Fatalf("runtime table must declare the text_search column as\n%s\ngot:\n%s", column, script)
	}
	if !strings.Contains(script, `USING gin ("text_search")`) {
		t.Fatalf("expected a GIN index on text_search, got:\n%s", script)
	}
}

func Test_createScript_noTextSearchColumnWithoutWithTextSearch(t *testing.T) {
	script := textSearchCreateScript(t, false)

	if strings.Contains(script, "text_search") || strings.Contains(script, "GENERATED") {
		t.Fatalf("text_search must only exist with WithTextSearch, got:\n%s", script)
	}
}
