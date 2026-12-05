package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/api"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

type CompileResult struct {
	PDFBase64 string `json:"pdfBase64"`
	Log       string `json:"log"`
	Error     string `json:"error"`
	Pages     int    `json:"pages"`
}

// Compile builds a LaTeX document with Tectonic and returns its PDF for preview.
func (a *App) Compile(tex string) CompileResult {
	if strings.TrimSpace(tex) == "" {
		return CompileResult{Error: "Enter a LaTeX document before compiling."}
	}

	tempDir, err := os.MkdirTemp("", "resume-tailor-*")
	if err != nil {
		return CompileResult{Error: fmt.Sprintf("Create temporary directory: %v", err)}
	}
	defer os.RemoveAll(tempDir)

	inputPath := filepath.Join(tempDir, "main.tex")
	if err := os.WriteFile(inputPath, []byte(tex), 0o600); err != nil {
		return CompileResult{Error: fmt.Sprintf("Write LaTeX source: %v", err)}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "tectonic", "-X", "compile", "main.tex")
	cmd.Dir = tempDir
	output, err := cmd.CombinedOutput()
	log := strings.TrimSpace(string(output))
	if ctx.Err() == context.DeadlineExceeded {
		return CompileResult{Log: log, Error: "Compilation timed out after 60 seconds."}
	}
	if err != nil {
		return CompileResult{Log: log, Error: fmt.Sprintf("Tectonic failed: %v", err)}
	}

	pdfPath := filepath.Join(tempDir, "main.pdf")
	pdf, err := os.ReadFile(pdfPath)
	if err != nil {
		return CompileResult{Log: log, Error: fmt.Sprintf("Read compiled PDF: %v", err)}
	}
	pages, err := api.PageCountFile(pdfPath)
	if err != nil {
		return CompileResult{Log: log, Error: fmt.Sprintf("Count PDF pages: %v", err)}
	}

	return CompileResult{
		PDFBase64: base64.StdEncoding.EncodeToString(pdf),
		Log:       log,
		Pages:     pages,
	}
}
