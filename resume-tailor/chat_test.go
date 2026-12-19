package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func TestChatResumeUsesProviderAndCurrentResume(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the fake Codex CLI uses a POSIX shell")
	}
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("CHAT_TEST_CAPTURE", dir)

	const codex = `#!/bin/sh
set -eu
if [ "$1" = "login" ]; then
  echo "Logged in using ChatGPT"
  exit 0
fi
while [ "$#" -gt 0 ]; do
  case "$1" in
    --output-schema) cp "$2" "$CHAT_TEST_CAPTURE/schema.json"; shift ;;
    --output-last-message) output="$2"; shift ;;
  esac
  shift
done
cat > "$CHAT_TEST_CAPTURE/prompt"
printf '%s' '{"summary":"Lead with the migration.","suggestions":[{"id":"b1","title":"Make it direct","rationale":"Avoids filler","text":"Migrated billing reports."}]}' > "$output"
`
	if err := os.WriteFile(filepath.Join(dir, "codex"), []byte(codex), 0o700); err != nil {
		t.Fatal(err)
	}
	path, err := settingsPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := writeSettings(path, Settings{Provider: "codex"}); err != nil {
		t.Fatal(err)
	}

	history := []string{"User: Which bullet goes first?", "Assistant: Start with the migration."}
	units := []EditableUnit{{ID: "b1", Text: "Worked on migrating billing reports."}}
	result := (&App{}).ChatResume(" Can you rewrite it? ", history, "Billing Team", units)
	if result.Error != "" || result.Summary != "Lead with the migration." || len(result.Suggestions) != 1 {
		t.Fatalf("unexpected chat result: %#v", result)
	}
	want := MatchSuggestion{
		ID: "b1", Title: "Make it direct", Rationale: "Avoids filler",
		OriginalText: units[0].Text, Text: "Migrated billing reports.",
	}
	if result.Suggestions[0] != want {
		t.Fatalf("suggestion = %#v, want %#v", result.Suggestions[0], want)
	}

	prompt, err := os.ReadFile(filepath.Join(dir, "prompt"))
	if err != nil {
		t.Fatal(err)
	}
	instructions, inputJSON, ok := strings.Cut(string(prompt), "\n\nInput JSON:\n")
	if !ok || instructions != resumeChatInstructions {
		t.Fatalf("unexpected chat prompt: %s", prompt)
	}
	var input resumeChatInput
	if err := json.Unmarshal([]byte(inputJSON), &input); err != nil {
		t.Fatal(err)
	}
	wantInput := resumeChatInput{
		Message: "Can you rewrite it?", History: history, ResumeContext: "Billing Team", Units: units,
	}
	if !reflect.DeepEqual(input, wantInput) {
		t.Fatalf("chat input = %#v, want %#v", input, wantInput)
	}

	schema, err := os.ReadFile(filepath.Join(dir, "schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var outputSchema struct {
		Required []string `json:"required"`
	}
	if err := json.Unmarshal(schema, &outputSchema); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(outputSchema.Required, []string{"summary", "suggestions"}) {
		t.Fatalf("unexpected chat schema: %s", schema)
	}
}

func TestChatResumeRejectsMissingInput(t *testing.T) {
	app := &App{}
	if result := app.ChatResume(" \t", nil, "Billing Team", nil); result.Error != "Enter a message first." {
		t.Fatalf("unexpected empty-message result: %#v", result)
	}
	if result := app.ChatResume("Review my resume", nil, " \t", nil); result.Error != "The selected resume has no content to review." {
		t.Fatalf("unexpected empty-resume result: %#v", result)
	}
}

func TestParseResumeChatReply(t *testing.T) {
	units := []EditableUnit{{ID: "b1", Text: "Migrated billing reports."}}
	const edit = `{"id":"b1","title":"Rewrite","rationale":"Make it direct","text":"Migrated reports."}`
	promptOnly := parseResumeChatReply(`{"summary":"This bullet is clear.","suggestions":[]}`, nil)
	if promptOnly.Error != "" || promptOnly.Summary != "This bullet is clear." || promptOnly.Suggestions == nil || len(promptOnly.Suggestions) != 0 {
		t.Fatalf("unexpected summary-only reply: %#v", promptOnly)
	}
	for _, tt := range []struct {
		name    string
		content string
		want    string
	}{
		{"empty summary", `{"summary":" ","suggestions":[]}`, "incomplete chat reply"},
		{"missing suggestions", `{"summary":"Reply"}`, "incomplete chat reply"},
		{"unexpected field", `{"summary":"Reply","suggestions":[],"score":80}`, "invalid chat reply"},
		{"trailing JSON", `{"summary":"Reply","suggestions":[]} {}`, "content after the chat reply"},
		{"unknown id", `{"summary":"Reply","suggestions":[{"id":"b2","text":"Migrated reports."}]}`, "invalid resume field"},
		{"duplicate id", `{"summary":"Reply","suggestions":[` + edit + `,` + edit + `]}`, "invalid resume field"},
		{"empty replacement", `{"summary":"Reply","suggestions":[{"id":"b1","text":" "}]}`, "invalid resume field"},
		{"unsupported skill", `{"summary":"Reply","suggestions":[{"id":"b1","text":"Migrated reports to Kubernetes."}]}`, `unsupported skill "kubernetes"`},
		{"too many suggestions", `{"summary":"Reply","suggestions":[` + strings.Repeat(edit+",", 6) + edit + `]}`, "too many review items"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			result := parseResumeChatReply(tt.content, units)
			if !strings.Contains(result.Error, tt.want) || len(result.Suggestions) != 0 {
				t.Fatalf("result = %#v, want error containing %q with no suggestions", result, tt.want)
			}
		})
	}
}
