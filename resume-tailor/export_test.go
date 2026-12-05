package main

import (
	"testing"
	"time"
)

func TestOutputStemSanitizesNames(t *testing.T) {
	if got, want := outputStem("../Acme Inc.", "Senior Engineer"), "Acme_Inc_Senior_Engineer_"+outputDateForTest(); got != want {
		t.Fatalf("outputStem() = %q, want %q", got, want)
	}
	if got := outputStem("", ""); got == "" || got[:7] != "Resume_" {
		t.Fatalf("empty names should use Resume prefix, got %q", got)
	}
}

func outputDateForTest() string {
	return time.Now().Format("2006-01-02")
}
