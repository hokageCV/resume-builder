package main

import (
	"encoding/base64"
	"os/exec"
	"strings"
	"testing"
)

func TestCompileRejectsEmptySource(t *testing.T) {
	result := (&App{}).Compile(" \n\t")
	if result.Error == "" {
		t.Fatal("expected an error for empty source")
	}
}

func TestCompileProducesSinglePagePDF(t *testing.T) {
	if _, err := exec.LookPath("tectonic"); err != nil {
		t.Skip("tectonic is not installed")
	}

	result := (&App{}).Compile(`\documentclass{article}
\begin{document}
Resume preview smoke test.
\end{document}`)
	if result.Error != "" {
		t.Fatalf("Compile returned error: %s\n%s", result.Error, result.Log)
	}
	if result.Pages != 1 {
		t.Fatalf("expected one page, got %d", result.Pages)
	}
	pdf, err := base64.StdEncoding.DecodeString(result.PDFBase64)
	if err != nil {
		t.Fatalf("PDF is not valid base64: %v", err)
	}
	if !strings.HasPrefix(string(pdf), "%PDF-") {
		t.Fatal("compiled data does not have a PDF header")
	}
}
