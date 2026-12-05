package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/zalando/go-keyring"
)

const (
	keyringService  = "resume-tailor"
	keyringUsername = "llm-api-key"
)

type Settings struct {
	BaseURL          string `json:"baseUrl"`
	Model            string `json:"model"`
	APIKeyConfigured bool   `json:"apiKeyConfigured"`
}

type savedSettings struct {
	BaseURL string `json:"baseUrl"`
	Model   string `json:"model"`
}

func defaultSettings() Settings {
	return Settings{
		BaseURL: "https://api.openai.com/v1",
		Model:   "gpt-4o-mini",
	}
}

func settingsPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find user config directory: %w", err)
	}
	return filepath.Join(configDir, "resume-tailor", "settings.json"), nil
}

func readSettings(path string) (Settings, error) {
	settings := defaultSettings()
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return settings, nil
	}
	if err != nil {
		return Settings{}, fmt.Errorf("read settings: %w", err)
	}
	var saved savedSettings
	if err := json.Unmarshal(data, &saved); err != nil {
		return Settings{}, fmt.Errorf("parse settings: %w", err)
	}
	if saved.BaseURL != "" {
		settings.BaseURL = saved.BaseURL
	}
	if saved.Model != "" {
		settings.Model = saved.Model
	}
	return settings, nil
}

func writeSettings(path string, settings Settings) error {
	if err := validateSettings(settings); err != nil {
		return err
	}
	data, err := json.MarshalIndent(savedSettings{
		BaseURL: strings.TrimRight(strings.TrimSpace(settings.BaseURL), "/"),
		Model:   strings.TrimSpace(settings.Model),
	}, "", "  ")
	if err != nil {
		return fmt.Errorf("encode settings: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create settings directory: %w", err)
	}
	temp, err := os.CreateTemp(filepath.Dir(path), ".settings-*.json")
	if err != nil {
		return fmt.Errorf("create temporary settings file: %w", err)
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)
	if err := temp.Chmod(0o600); err != nil {
		temp.Close()
		return fmt.Errorf("secure settings file: %w", err)
	}
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return fmt.Errorf("write settings: %w", err)
	}
	if err := temp.Close(); err != nil {
		return fmt.Errorf("close settings file: %w", err)
	}
	if err := os.Rename(tempPath, path); err != nil {
		return fmt.Errorf("save settings: %w", err)
	}
	return nil
}

func validateSettings(settings Settings) error {
	parsed, err := url.Parse(strings.TrimSpace(settings.BaseURL))
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return fmt.Errorf("base URL must be an http or https URL")
	}
	if strings.TrimSpace(settings.Model) == "" {
		return fmt.Errorf("model is required")
	}
	return nil
}

func (a *App) GetSettings() (Settings, error) {
	path, err := settingsPath()
	if err != nil {
		return Settings{}, err
	}
	settings, err := readSettings(path)
	if err != nil {
		return Settings{}, err
	}
	_, err = keyring.Get(keyringService, keyringUsername)
	settings.APIKeyConfigured = err == nil
	return settings, nil
}

// SaveSettings persists non-secret options to the user config directory and
// keeps the API key in the operating system keyring.
func (a *App) SaveSettings(settings Settings, apiKey string, clearAPIKey bool) error {
	settings.BaseURL = strings.TrimRight(strings.TrimSpace(settings.BaseURL), "/")
	settings.Model = strings.TrimSpace(settings.Model)
	if err := validateSettings(settings); err != nil {
		return err
	}
	if clearAPIKey {
		if err := keyring.Delete(keyringService, keyringUsername); err != nil && err != keyring.ErrNotFound {
			return fmt.Errorf("remove API key from keyring: %w", err)
		}
	} else if apiKey = strings.TrimSpace(apiKey); apiKey != "" {
		if err := keyring.Set(keyringService, keyringUsername, apiKey); err != nil {
			return fmt.Errorf("save API key to keyring: %w", err)
		}
	}
	path, err := settingsPath()
	if err != nil {
		return err
	}
	return writeSettings(path, settings)
}

func readAPIKey() (string, error) {
	key, err := keyring.Get(keyringService, keyringUsername)
	if err == keyring.ErrNotFound {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read API key from keyring: %w", err)
	}
	return key, nil
}
