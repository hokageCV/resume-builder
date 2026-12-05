package main

import (
	"strings"
	"testing"
)

func TestExtractUnitsFindsSummaryAndResumeItemsOnlyInBody(t *testing.T) {
	tex := `\newcommand{\resumeItem}[1]{#1}
\begin{document}
\section*{Summary}
\begin{itemize}
\item A short professional summary.
\end{itemize}
% \resumeItem{commented-out bullet}
\resumeItem{Built a system with {nested} groups.}
\end{document}`

	units, err := ExtractUnits(tex)
	if err != nil {
		t.Fatal(err)
	}
	if len(units) != 2 {
		t.Fatalf("expected summary and one bullet, got %#v", units)
	}
	if units[0].ID != "b1" || units[0].Text != "A short professional summary." {
		t.Errorf("unexpected summary unit: %#v", units[0])
	}
	if units[1].ID != "b2" || units[1].Text != "Built a system with {nested} groups." {
		t.Errorf("unexpected bullet unit: %#v", units[1])
	}
}

func TestApplyEditsEscapesAndPreservesSurroundingSource(t *testing.T) {
	tex := "\\documentclass{article}\n\\begin{document}\n\\resumeItem{Old text}\n\\end{document}\n"
	updated, err := ApplyEdits(tex, []UnitEdit{{ID: "b1", Text: `Built C# tools & improved speed by 50%.`}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(updated, "\\documentclass{article}\n") {
		t.Fatal("preamble changed")
	}
	if !strings.Contains(updated, `\resumeItem{Built C\# tools \& improved speed by 50\%.}`) {
		t.Fatalf("replacement was not correctly escaped: %s", updated)
	}
	if !strings.HasSuffix(updated, "\\end{document}\n") {
		t.Fatal("document ending changed")
	}
}

func TestApplyEditsRejectsInvalidEdits(t *testing.T) {
	tex := "\\begin{document}\\resumeItem{Original}\\end{document}"
	for _, edits := range [][]UnitEdit{
		{{ID: "missing", Text: "Replacement"}},
		{{ID: "b1", Text: " "}},
		{{ID: "b1", Text: "First"}, {ID: "b1", Text: "Second"}},
	} {
		if _, err := ApplyEdits(tex, edits); err == nil {
			t.Errorf("expected error for edits %#v", edits)
		}
	}
}

func TestApplySelectedEditsRejectsStaleSource(t *testing.T) {
	tex := `\begin{document}\resumeItem{changed}\end{document}`
	_, err := (&App{}).ApplySelectedEdits(tex, []UnitEdit{{ID: "b1", OriginalText: "previous", Text: "replacement"}})
	if err == nil {
		t.Fatal("expected stale edit to be rejected")
	}
}

func TestExtractUnitsRejectsMalformedDocument(t *testing.T) {
	if _, err := ExtractUnits(`\resumeItem{not in a document}`); err == nil {
		t.Fatal("expected an error when document body is missing")
	}
	if _, err := ExtractUnits("\\begin{document}\\resumeItem{unclosed\\end{document}"); err == nil {
		t.Fatal("expected an error for an unclosed resumeItem")
	}
}

func TestExtractUnitsSkipsCommentsAfterLineBreaks(t *testing.T) {
	tex := `\begin{document}
\\% \resumeItem{This is commented out}
\resumeItem{This is visible.}
\end{document}`
	units, err := ExtractUnits(tex)
	if err != nil {
		t.Fatal(err)
	}
	if len(units) != 1 || units[0].Text != "This is visible." {
		t.Fatalf("unexpected units: %#v", units)
	}
}

func TestEscapeLatexText(t *testing.T) {
	got := EscapeLatexText(`# $ _ { } ~ ^ \`)
	want := `\# \$ \_ \{ \} \textasciitilde{} \textasciicircum{} \textbackslash{}`
	if got != want {
		t.Fatalf("EscapeLatexText() = %q, want %q", got, want)
	}
}
