package main

import "testing"

func TestParseEditsAcceptsValidSubset(t *testing.T) {
	units := []EditableUnit{
		{ID: "b1", Text: "Built a reliable search feature"},
		{ID: "b2", Text: "Reduced request time by 40 percent"},
	}
	edits, err := parseEdits(`[{"id":"b1","text":"Built a dependable search feature"}]`, units)
	if err != nil {
		t.Fatal(err)
	}
	if len(edits) != 1 || edits[0].ID != "b1" {
		t.Fatalf("unexpected edits: %#v", edits)
	}
}

func TestParseEditsRejectsInvalidOutput(t *testing.T) {
	units := []EditableUnit{{ID: "b1", Text: "Short original text"}}
	for _, response := range []string{
		`null`,
		`{"id":"b1","text":"not an array"}`,
		`[{"id":"unknown","text":"new text"}]`,
		`[{"id":"b1","text":"first"},{"id":"b1","text":"second"}]`,
		`[{"id":"b1","text":"   "}]`,
		`[{"id":"b1","text":"this replacement is much too long for the source"}]`,
		`[{"id":"b1","text":"\\textbf{unsupported latex}"}]`,
		`[] trailing`,
	} {
		if _, err := parseEdits(response, units); err == nil {
			t.Errorf("expected invalid response to be rejected: %s", response)
		}
	}
}

func TestLongestUnitsReturnsOnlyRequestedLongestUnits(t *testing.T) {
	units := []EditableUnit{
		{ID: "b1", Text: "short"},
		{ID: "b2", Text: "the longest edited resume statement"},
		{ID: "b3", Text: "a medium edited statement"},
	}
	selected := longestUnits(units, []string{"b1", "b2", "b3"}, 2)
	if len(selected) != 2 || selected[0].ID != "b2" || selected[1].ID != "b3" {
		t.Fatalf("unexpected selected units: %#v", selected)
	}
}

func TestSafeCompilerSummaryDoesNotExposeSourceText(t *testing.T) {
	log := "error: main.tex:12: Undefined control sequence \\privatePreambleMacro"
	got := safeCompilerSummary(log)
	if got != "Tectonic reported an error at source line 12: Undefined control sequence" {
		t.Fatalf("unexpected sanitized diagnostic: %q", got)
	}
	if got := safeCompilerSummary("compiler crashed with private source text"); got != "Tectonic reported a compilation error; inspect the full log in the app." {
		t.Fatalf("unexpected fallback diagnostic: %q", got)
	}
}
