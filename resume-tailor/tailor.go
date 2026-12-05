package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	openai "github.com/sashabaranov/go-openai"
)

type TailorResult struct {
	Edits []UnitEdit `json:"edits"`
	Tex   string     `json:"tex"`
	Error string     `json:"error"`
}

// RepairCompile asks the model to resolve a compiler error by changing only
// extracted body text; the source preamble is never sent.
func (a *App) RepairCompile(facts, tex, compilerLog string) TailorResult {
	if strings.TrimSpace(compilerLog) == "" {
		return TailorResult{Error: "No compiler log is available."}
	}
	units, err := ExtractUnits(tex)
	if err != nil {
		return TailorResult{Error: err.Error()}
	}
	if len(units) == 0 {
		return TailorResult{Error: "No editable units are available to repair."}
	}
	diagnostic := safeCompilerSummary(compilerLog)
	instruction := `The source failed to compile. Fix only the supplied body text.
Do not add or remove LaTeX commands, environments, or document structure.
Use only this sanitized compiler diagnostic: ` + diagnostic
	edits, err := a.requestEdits("", facts, units, instruction)
	if err != nil {
		return TailorResult{Error: err.Error()}
	}
	if len(edits) == 0 {
		return TailorResult{Error: "The model returned no repair edits."}
	}
	fixedTex, err := ApplyEdits(tex, edits)
	if err != nil {
		return TailorResult{Error: fmt.Sprintf("Apply repair edits: %v", err)}
	}
	return TailorResult{Edits: edits, Tex: fixedTex}
}

func safeCompilerSummary(log string) string {
	errorLine := regexp.MustCompile(`(?m)^error:\s*(?:[^:\r\n]+:)?([0-9]+):\s*([A-Za-z ]+)`)
	match := errorLine.FindStringSubmatch(log)
	if len(match) != 3 {
		return "Tectonic reported a compilation error; inspect the full log in the app."
	}
	return "Tectonic reported an error at source line " + match[1] + ": " + strings.TrimSpace(match[2])
}

// Shorten retries the longest changed units after a multi-page PDF result.
func (a *App) Shorten(jobDescription, facts, tex string, editedIDs []string) TailorResult {
	units, err := ExtractUnits(tex)
	if err != nil {
		return TailorResult{Error: err.Error()}
	}
	selected := longestUnits(units, editedIDs, 2)
	if len(selected) == 0 {
		return TailorResult{Error: "No edited units are available to shorten."}
	}
	edits, err := a.requestEdits(jobDescription, facts, selected, `Shorten every supplied unit while preserving its factual meaning.
Aim for at least 10% fewer characters per unit. Return only those unit IDs.`)
	if err != nil {
		return TailorResult{Error: err.Error()}
	}
	originals := make(map[string]string, len(selected))
	for _, unit := range selected {
		originals[unit.ID] = unit.Text
	}
	for _, edit := range edits {
		if utf8.RuneCountInString(edit.Text) >= utf8.RuneCountInString(originals[edit.ID]) {
			return TailorResult{Error: fmt.Sprintf("The model did not shorten unit %q.", edit.ID)}
		}
	}
	if len(edits) == 0 {
		return TailorResult{Error: "The model returned no shortened units."}
	}
	shortenedTex, err := ApplyEdits(tex, edits)
	if err != nil {
		return TailorResult{Error: fmt.Sprintf("Apply shortened edits: %v", err)}
	}
	return TailorResult{Edits: edits, Tex: shortenedTex}
}

type tailorInput struct {
	JobDescription string         `json:"jobDescription"`
	Facts          string         `json:"facts"`
	Units          []EditableUnit `json:"units"`
}

// Tailor asks the configured OpenAI-compatible endpoint for body-text edits.
// The source preamble and LaTeX structure are not included in the request.
func (a *App) Tailor(jobDescription, facts, tex string) TailorResult {
	if strings.TrimSpace(jobDescription) == "" {
		return TailorResult{Error: "Enter a job description first."}
	}
	units, err := ExtractUnits(tex)
	if err != nil {
		return TailorResult{Error: err.Error()}
	}
	if len(units) == 0 {
		return TailorResult{Error: "No editable units found. Add \\resumeItem{...} bullets or a Summary section with an item."}
	}

	edits, err := a.requestEdits(jobDescription, facts, units, "")
	if err != nil {
		return TailorResult{Error: err.Error()}
	}
	tailoredTex, err := ApplyEdits(tex, edits)
	if err != nil {
		return TailorResult{Error: fmt.Sprintf("Apply edits: %v", err)}
	}
	return TailorResult{Edits: edits, Tex: tailoredTex}
}

func (a *App) requestEdits(jobDescription, facts string, units []EditableUnit, extraInstruction string) ([]UnitEdit, error) {
	settings, err := a.GetSettings()
	if err != nil {
		return nil, fmt.Errorf("load settings: %w", err)
	}
	input, err := json.Marshal(tailorInput{
		JobDescription: jobDescription,
		Facts:          facts,
		Units:          units,
	})
	if err != nil {
		return nil, fmt.Errorf("encode tailoring input: %w", err)
	}
	systemMessage := `You tailor resume text to a job description without inventing facts.
Return a JSON array only. Each element must have exactly "id" and "text".
Only edit the supplied units. Keep every statement factual and supported by
the supplied facts or original unit text. Do not add skills, tools, employers,
dates, metrics, or outcomes. Return plain text only, never LaTeX commands.
Keep each edit concise and no longer than its original text plus 10%. You may
omit units that do not need changes.`
	if extraInstruction != "" {
		systemMessage += "\n\n" + extraInstruction
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	var content string
	if settings.Provider == "codex" {
		content, err = runCodexEdits(ctx, settings.Model, systemMessage, input)
	} else {
		apiKey, keyErr := readAPIKey()
		if keyErr != nil {
			return nil, keyErr
		}
		config := openai.DefaultConfig(apiKey)
		config.BaseURL = settings.BaseURL
		client := openai.NewClientWithConfig(config)
		response, requestErr := client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
			Model: settings.Model,
			Messages: []openai.ChatCompletionMessage{
				{Role: openai.ChatMessageRoleSystem, Content: systemMessage},
				{Role: openai.ChatMessageRoleUser, Content: string(input)},
			},
			Temperature: 0.2,
			MaxTokens:   1400,
		})
		if requestErr != nil {
			return nil, fmt.Errorf("tailoring request failed: %w", requestErr)
		}
		if len(response.Choices) == 0 {
			return nil, fmt.Errorf("the model returned no response")
		}
		content = response.Choices[0].Message.Content
	}
	if err != nil {
		return nil, err
	}
	edits, err := parseEdits(content, units)
	if err != nil {
		return nil, err
	}
	originals := make(map[string]string, len(units))
	for _, unit := range units {
		originals[unit.ID] = unit.Text
	}
	for i := range edits {
		edits[i].OriginalText = originals[edits[i].ID]
	}
	if err := validateKnownSkills(edits, units, facts); err != nil {
		return nil, err
	}
	return edits, nil
}

func parseEdits(content string, units []EditableUnit) ([]UnitEdit, error) {
	var edits []UnitEdit
	decoder := json.NewDecoder(strings.NewReader(strings.TrimSpace(content)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&edits); err != nil {
		return nil, fmt.Errorf("model returned invalid JSON edits: %w", err)
	}
	if edits == nil {
		return nil, fmt.Errorf("model response must be a JSON array")
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("model returned content after the JSON edits")
	}

	originals := make(map[string]string, len(units))
	for _, unit := range units {
		originals[unit.ID] = unit.Text
	}
	seen := make(map[string]bool, len(edits))
	for _, edit := range edits {
		original, exists := originals[edit.ID]
		if !exists {
			return nil, fmt.Errorf("model returned unknown unit ID %q", edit.ID)
		}
		if seen[edit.ID] {
			return nil, fmt.Errorf("model returned duplicate edits for %q", edit.ID)
		}
		seen[edit.ID] = true
		if strings.TrimSpace(edit.Text) == "" {
			return nil, fmt.Errorf("model returned an empty edit for %q", edit.ID)
		}
		originalLength := utf8.RuneCountInString(original)
		maxLength := originalLength + (originalLength+9)/10
		if utf8.RuneCountInString(edit.Text) > maxLength {
			return nil, fmt.Errorf("model edit for %q exceeds the original length by more than 10%%", edit.ID)
		}
		if strings.Contains(edit.Text, `\`) {
			return nil, fmt.Errorf("model edit for %q contains LaTeX commands; expected plain text", edit.ID)
		}
	}
	return edits, nil
}

func longestUnits(units []EditableUnit, ids []string, limit int) []EditableUnit {
	selectedIDs := make(map[string]bool, len(ids))
	for _, id := range ids {
		selectedIDs[id] = true
	}
	selected := make([]EditableUnit, 0, len(ids))
	for _, unit := range units {
		if selectedIDs[unit.ID] {
			selected = append(selected, unit)
		}
	}
	sort.Slice(selected, func(i, j int) bool {
		return utf8.RuneCountInString(selected[i].Text) > utf8.RuneCountInString(selected[j].Text)
	})
	if len(selected) > limit {
		selected = selected[:limit]
	}
	return selected
}
