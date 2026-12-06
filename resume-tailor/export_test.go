package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestOutputStemSanitizesNames(t *testing.T) {
	if got, want := outputStem("../Acme Inc. Backend Resume", false), "Acme_Inc_Backend_Resume"; got != want {
		t.Fatalf("outputStem() = %q, want %q", got, want)
	}
	if got := outputStem("", false); got != "Resume" {
		t.Fatalf("empty names should use Resume prefix, got %q", got)
	}
	timestamp := strings.TrimPrefix(outputStem("Resume", true), "Resume_")
	if _, err := time.Parse("2006-01-02_150405", timestamp); err != nil {
		t.Fatalf("timestamp suffix is invalid: %q (%v)", timestamp, err)
	}
}

func TestUniqueOutputStemAvoidsOverwriting(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "Resume.pdf"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "Resume_2.tex"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if got := uniqueOutputStem(dir, "Resume", ".pdf", ".tex"); got != "Resume_3" {
		t.Fatalf("uniqueOutputStem() = %q, want Resume_3", got)
	}
}
