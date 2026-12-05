package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var codexEditsSchema = []byte(`{
  "type": "object",
  "properties": {
    "edits": {
      "type": "array",
      "items": {
        "type": "object",
        "properties": {
          "id": {"type": "string"},
          "text": {"type": "string"}
        },
        "required": ["id", "text"],
        "additionalProperties": false
      }
    }
  },
  "required": ["edits"],
  "additionalProperties": false
}`)

func codexLoginStatus() error {
	path, err := exec.LookPath("codex")
	if err != nil {
		return fmt.Errorf("Codex CLI is not installed or not on PATH")
	}
	output, err := exec.Command(path, "login", "status").CombinedOutput()
	if err != nil || !strings.Contains(string(output), "ChatGPT") {
		return fmt.Errorf("Codex CLI is not signed in with ChatGPT")
	}
	return nil
}

func runCodexEdits(ctx context.Context, model, instructions string, input []byte) (string, error) {
	response, err := runCodexStructured(ctx, model, instructions, input, codexEditsSchema)
	if err != nil {
		return "", err
	}
	var result struct {
		Edits []UnitEdit `json:"edits"`
	}
	if err := json.Unmarshal([]byte(response), &result); err != nil || result.Edits == nil {
		return "", fmt.Errorf("Codex returned an invalid edits object")
	}
	encoded, err := json.Marshal(result.Edits)
	if err != nil {
		return "", fmt.Errorf("encode Codex edits: %w", err)
	}
	return string(encoded), nil
}

func runCodexStructured(ctx context.Context, model, instructions string, input, schema []byte) (string, error) {
	path, err := exec.LookPath("codex")
	if err != nil {
		return "", fmt.Errorf("Codex CLI is not installed or not on PATH")
	}
	if err := codexLoginStatus(); err != nil {
		return "", err
	}
	tempDir, err := os.MkdirTemp("", "resume-tailor-codex-*")
	if err != nil {
		return "", fmt.Errorf("create Codex working directory: %w", err)
	}
	defer os.RemoveAll(tempDir)

	schemaPath := filepath.Join(tempDir, "response.schema.json")
	if err := os.WriteFile(schemaPath, schema, 0o600); err != nil {
		return "", fmt.Errorf("write Codex response schema: %w", err)
	}
	responsePath := filepath.Join(tempDir, "response.json")
	prompt := instructions + "\n\nInput JSON:\n" + string(input)

	args := []string{
		"exec", "--ephemeral", "--sandbox", "read-only", "--skip-git-repo-check",
		"--ignore-user-config", "--disable", "shell_tool", "--disable", "browser_use",
		"--disable", "computer_use",
	}
	if strings.TrimSpace(model) != "" {
		args = append(args, "--model", model)
	}
	args = append(args, "--output-schema", schemaPath, "--output-last-message", responsePath, "-")
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir = tempDir
	cmd.Stdin = strings.NewReader(prompt)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		message := strings.TrimSpace(stderr.String() + "\n" + stdout.String())
		if len(message) > 1200 {
			message = message[len(message)-1200:]
		}
		if ctx.Err() == context.DeadlineExceeded {
			return "", fmt.Errorf("Codex request timed out")
		}
		if message == "" {
			return "", fmt.Errorf("Codex CLI request failed: %w", err)
		}
		return "", fmt.Errorf("Codex CLI request failed: %s", message)
	}
	response, err := os.ReadFile(responsePath)
	if err != nil {
		return "", fmt.Errorf("read Codex response: %w", err)
	}
	if !json.Valid(response) {
		return "", fmt.Errorf("Codex returned invalid JSON")
	}
	return string(response), nil
}
