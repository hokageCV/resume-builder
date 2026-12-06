package main

import (
	"archive/zip"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx context.Context
}

func (a *App) SaveDraft(tex, pdfBase64 string) (string, error) {
	pdf, err := base64.StdEncoding.DecodeString(pdfBase64)
	if err != nil {
		return "", fmt.Errorf("decode PDF: %w", err)
	}
	settings, err := configuredExportSettings()
	if err != nil {
		return "", err
	}
	downloads, err := downloadsDir()
	if err != nil {
		return "", err
	}
	stem := uniqueOutputStem(downloads, outputStem(settings.DefaultResumeName, settings.IncludeTimestamp), ".pdf", ".tex")
	basePath := filepath.Join(downloads, stem)
	pdfPath := basePath + ".pdf"
	if err := os.WriteFile(pdfPath, pdf, 0o600); err != nil {
		return "", err
	}
	if err := os.WriteFile(basePath+".tex", []byte(tex), 0o600); err != nil {
		_ = os.Remove(pdfPath)
		return "", err
	}
	return basePath, nil
}

func (a *App) SavePDF(pdfBase64 string) (string, error) {
	pdf, err := base64.StdEncoding.DecodeString(pdfBase64)
	if err != nil {
		return "", fmt.Errorf("decode PDF: %w", err)
	}
	settings, err := configuredExportSettings()
	if err != nil {
		return "", err
	}
	downloads, err := downloadsDir()
	if err != nil {
		return "", err
	}
	stem := uniqueOutputStem(downloads, outputStem(settings.DefaultResumeName, settings.IncludeTimestamp), ".pdf")
	path := filepath.Join(downloads, stem+".pdf")
	if err := os.WriteFile(path, pdf, 0o600); err != nil {
		return "", err
	}
	return path, nil
}

func (a *App) ExportSource(tex string) (string, error) {
	if a.ctx == nil {
		return "", fmt.Errorf("desktop file dialog is unavailable")
	}
	settings, err := configuredExportSettings()
	if err != nil {
		return "", err
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Export LaTeX source",
		DefaultFilename: outputStem(settings.DefaultResumeName, settings.IncludeTimestamp) + ".zip",
		Filters:         []runtime.FileFilter{{DisplayName: "ZIP archive", Pattern: "*.zip"}},
	})
	if err != nil || path == "" {
		return path, err
	}
	if filepath.Ext(path) == "" {
		path += ".zip"
	}
	file, err := os.Create(path)
	if err != nil {
		return "", err
	}
	archive := zip.NewWriter(file)
	entry, err := archive.Create("main.tex")
	if err == nil {
		_, err = io.WriteString(entry, tex)
	}
	closeErr := archive.Close()
	fileErr := file.Close()
	if err != nil {
		return "", err
	}
	if closeErr != nil {
		return "", closeErr
	}
	if fileErr != nil {
		return "", fileErr
	}
	return path, nil
}

func configuredExportSettings() (Settings, error) {
	path, err := settingsPath()
	if err != nil {
		return Settings{}, err
	}
	settings, err := readSettings(path)
	if err != nil {
		return Settings{}, fmt.Errorf("load export filename setting: %w", err)
	}
	return settings, nil
}

func downloadsDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find home directory: %w", err)
	}
	dir := filepath.Join(home, "Downloads")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create Downloads directory: %w", err)
	}
	return dir, nil
}

func outputStem(resumeName string, includeTimestamp bool) string {
	clean := func(value string) string {
		var b strings.Builder
		lastUnderscore := false
		for _, r := range strings.TrimSpace(value) {
			if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
				b.WriteRune(r)
				lastUnderscore = false
			} else if !lastUnderscore && b.Len() > 0 {
				b.WriteByte('_')
				lastUnderscore = true
			}
		}
		return strings.Trim(b.String(), "_")
	}
	stem := clean(resumeName)
	if stem == "" {
		stem = "Resume"
	}
	if includeTimestamp {
		stem += "_" + time.Now().Format("2006-01-02_150405")
	}
	return stem
}

func uniqueOutputStem(dir, stem string, extensions ...string) string {
	for suffix := 1; ; suffix++ {
		candidate := stem
		if suffix > 1 {
			candidate = fmt.Sprintf("%s_%d", stem, suffix)
		}
		exists := false
		for _, extension := range extensions {
			_, err := os.Stat(filepath.Join(dir, candidate+extension))
			if err == nil {
				exists = true
				break
			}
			if !os.IsNotExist(err) {
				return candidate
			}
		}
		if !exists {
			return candidate
		}
	}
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
