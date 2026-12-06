package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadSettingsDefaultsWhenMissing(t *testing.T) {
	settings, err := readSettings(filepath.Join(t.TempDir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if settings.BaseURL != "https://api.openai.com/v1" || settings.Model != "gpt-4o-mini" {
		t.Fatalf("unexpected defaults: %#v", settings)
	}
	if settings.DefaultResumeName != "Resume" {
		t.Fatalf("unexpected default export name: %q", settings.DefaultResumeName)
	}
	if settings.IncludeTimestamp {
		t.Fatal("timestamp should be disabled by default")
	}
	if settings.Provider != "openai-compatible" {
		t.Fatalf("unexpected default provider: %q", settings.Provider)
	}
}

func TestCodexSettingsDoNotRequireAnAPIBaseURL(t *testing.T) {
	if err := validateSettings(Settings{Provider: "codex", Model: "gpt-5.4"}); err != nil {
		t.Fatal(err)
	}
	if err := validateSettings(Settings{Provider: "codex"}); err != nil {
		t.Fatalf("Codex CLI should be allowed to choose its default model: %v", err)
	}
}

func TestWriteSettingsStoresOnlyNonSecretValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config", "settings.json")
	settings := Settings{
		BaseURL:           " http://localhost:11434/v1/ ",
		Model:             " local-model ",
		DefaultResumeName: "  Backend Resume  ",
		IncludeTimestamp:  true,
		APIKeyConfigured:  true,
	}
	if err := writeSettings(path, settings); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "apiKey") || strings.Contains(string(data), "APIKey") {
		t.Fatalf("settings file must not contain API key state: %s", data)
	}
	loaded, err := readSettings(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.BaseURL != "http://localhost:11434/v1" || loaded.Model != "local-model" || loaded.DefaultResumeName != "Backend Resume" || !loaded.IncludeTimestamp {
		t.Fatalf("unexpected persisted settings: %#v", loaded)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("settings permissions = %o, want 600", got)
	}
}

func TestValidateSettings(t *testing.T) {
	for _, settings := range []Settings{
		{BaseURL: "file:///etc/passwd", Model: "model"},
		{BaseURL: "https://", Model: "model"},
		{BaseURL: "https://api.example.test/v1", Model: ""},
	} {
		if err := validateSettings(settings); err == nil {
			t.Errorf("expected invalid settings: %#v", settings)
		}
	}
	if err := validateSettings(Settings{BaseURL: "https://api.example.test/v1", Model: "model"}); err != nil {
		t.Fatal(err)
	}
}
