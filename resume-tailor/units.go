package main

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
)

// EditableUnit is a body-text span that can be safely replaced without
// changing the surrounding LaTeX structure.
type EditableUnit struct {
	ID   string `json:"id"`
	Text string `json:"text"`

	start int
	end   int
}

type UnitEdit struct {
	ID           string `json:"id"`
	OriginalText string `json:"originalText"`
	Text         string `json:"text"`
}

func (a *App) ApplySelectedEdits(tex string, edits []UnitEdit) (string, error) {
	units, err := ExtractUnits(tex)
	if err != nil {
		return "", err
	}
	current := make(map[string]string, len(units))
	for _, unit := range units {
		current[unit.ID] = unit.Text
	}
	for _, edit := range edits {
		if original, ok := current[edit.ID]; !ok || original != edit.OriginalText {
			return "", fmt.Errorf("source changed since edit %q was proposed; tailor again", edit.ID)
		}
	}
	return ApplyEdits(tex, edits)
}

// ExtractUnits finds resumeItem arguments and the first item under a Summary
// section. The preamble is deliberately excluded.
func ExtractUnits(tex string) ([]EditableUnit, error) {
	bodyStart := strings.Index(tex, `\begin{document}`)
	if bodyStart < 0 {
		return nil, fmt.Errorf("missing \\begin{document}")
	}
	bodyStart += len(`\begin{document}`)
	bodyEnd := len(tex)
	if end := strings.Index(tex[bodyStart:], `\end{document}`); end >= 0 {
		bodyEnd = bodyStart + end
	}

	units, err := findResumeItems(tex, bodyStart, bodyEnd)
	if err != nil {
		return nil, err
	}
	summary, err := findSummaryItem(tex, bodyStart, bodyEnd)
	if err != nil {
		return nil, err
	}
	if summary != nil {
		units = append(units, *summary)
	}

	sort.Slice(units, func(i, j int) bool { return units[i].start < units[j].start })
	for i := range units {
		units[i].ID = fmt.Sprintf("b%d", i+1)
	}
	return units, nil
}

// ApplyEdits replaces unit contents while keeping all text outside those spans
// byte-for-byte unchanged. Inserted text is escaped as plain LaTeX text.
func ApplyEdits(tex string, edits []UnitEdit) (string, error) {
	units, err := ExtractUnits(tex)
	if err != nil {
		return "", err
	}
	byID := make(map[string]EditableUnit, len(units))
	for _, unit := range units {
		byID[unit.ID] = unit
	}

	seen := make(map[string]bool, len(edits))
	type replacement struct {
		start int
		end   int
		text  string
	}
	replacements := make([]replacement, 0, len(edits))
	for _, edit := range edits {
		unit, ok := byID[edit.ID]
		if !ok {
			return "", fmt.Errorf("unknown unit ID %q", edit.ID)
		}
		if seen[edit.ID] {
			return "", fmt.Errorf("duplicate edit for unit %q", edit.ID)
		}
		if strings.TrimSpace(edit.Text) == "" {
			return "", fmt.Errorf("edit for unit %q is empty", edit.ID)
		}
		seen[edit.ID] = true
		replacements = append(replacements, replacement{
			start: unit.start,
			end:   unit.end,
			text:  EscapeLatexText(edit.Text),
		})
	}

	sort.Slice(replacements, func(i, j int) bool {
		return replacements[i].start > replacements[j].start
	})
	for _, replacement := range replacements {
		tex = tex[:replacement.start] + replacement.text + tex[replacement.end:]
	}
	return tex, nil
}

// EscapeLatexText makes a plain-text edit safe to insert in a LaTeX body.
func EscapeLatexText(text string) string {
	var escaped strings.Builder
	for _, r := range text {
		switch r {
		case '&', '%', '$', '#', '_', '{', '}':
			escaped.WriteByte('\\')
			escaped.WriteRune(r)
		case '~':
			escaped.WriteString(`\textasciitilde{}`)
		case '^':
			escaped.WriteString(`\textasciicircum{}`)
		case '\\':
			escaped.WriteString(`\textbackslash{}`)
		default:
			if unicode.IsSpace(r) {
				escaped.WriteByte(' ')
			} else {
				escaped.WriteRune(r)
			}
		}
	}
	return escaped.String()
}

func findResumeItems(tex string, start, end int) ([]EditableUnit, error) {
	var units []EditableUnit
	for pos := start; pos < end; {
		next, ok := nextCommand(tex, pos, end)
		if !ok {
			break
		}
		name, commandEnd := readCommand(tex, next, end)
		if name != "resumeItem" {
			pos = commandEnd
			continue
		}
		groupStart := skipSpace(tex, commandEnd, end)
		if groupStart >= end || tex[groupStart] != '{' {
			pos = commandEnd
			continue
		}
		groupEnd, err := balancedGroupEnd(tex, groupStart, end)
		if err != nil {
			return nil, fmt.Errorf("resumeItem at byte %d: %w", next, err)
		}
		units = append(units, EditableUnit{
			Text:  tex[groupStart+1 : groupEnd],
			start: groupStart + 1,
			end:   groupEnd,
		})
		pos = groupEnd + 1
	}
	return units, nil
}

func findSummaryItem(tex string, start, end int) (*EditableUnit, error) {
	for pos := start; pos < end; {
		next, ok := nextCommand(tex, pos, end)
		if !ok {
			return nil, nil
		}
		name, commandEnd := readCommand(tex, next, end)
		if name != "section" {
			pos = commandEnd
			continue
		}
		if commandEnd < end && tex[commandEnd] == '*' {
			commandEnd++
		}
		groupStart := skipSpace(tex, commandEnd, end)
		if groupStart >= end || tex[groupStart] != '{' {
			pos = commandEnd
			continue
		}
		groupEnd, err := balancedGroupEnd(tex, groupStart, end)
		if err != nil {
			return nil, fmt.Errorf("section heading at byte %d: %w", next, err)
		}
		nextSection, found := nextCommand(tex, groupEnd+1, end)
		sectionEnd := end
		if found {
			for commandPos := nextSection; commandPos < end; {
				commandName, afterCommand := readCommand(tex, commandPos, end)
				if commandName == "section" {
					sectionEnd = commandPos
					break
				}
				nextPos, hasCommand := nextCommand(tex, afterCommand, end)
				if !hasCommand {
					break
				}
				commandPos = nextPos
			}
		}
		if strings.Contains(strings.ToLower(tex[groupStart:groupEnd+1]), "summary") {
			unit, err := firstItemContent(tex, groupEnd+1, sectionEnd)
			return unit, err
		}
		pos = groupEnd + 1
	}
	return nil, nil
}

func firstItemContent(tex string, start, end int) (*EditableUnit, error) {
	itemStart := -1
	itemEnd := -1
	for pos := start; pos < end; {
		next, ok := nextCommand(tex, pos, end)
		if !ok {
			break
		}
		name, commandEnd := readCommand(tex, next, end)
		switch name {
		case "item":
			if itemStart < 0 {
				itemStart = commandEnd
			} else {
				itemEnd = next
			}
		case "end":
			groupStart := skipSpace(tex, commandEnd, end)
			if groupStart < end && tex[groupStart] == '{' {
				groupEnd, err := balancedGroupEnd(tex, groupStart, end)
				if err != nil {
					return nil, err
				}
				if strings.TrimSpace(tex[groupStart+1:groupEnd]) == "itemize" && itemStart >= 0 {
					itemEnd = next
				}
				commandEnd = groupEnd + 1
			}
		}
		if itemEnd >= 0 {
			break
		}
		pos = commandEnd
	}
	if itemStart < 0 {
		return nil, nil
	}
	if itemEnd < 0 {
		itemEnd = end
	}
	for itemStart < itemEnd && unicode.IsSpace(rune(tex[itemStart])) {
		itemStart++
	}
	for itemEnd > itemStart && unicode.IsSpace(rune(tex[itemEnd-1])) {
		itemEnd--
	}
	if itemStart == itemEnd {
		return nil, nil
	}
	return &EditableUnit{Text: tex[itemStart:itemEnd], start: itemStart, end: itemEnd}, nil
}

func nextCommand(tex string, start, end int) (int, bool) {
	for pos := start; pos < end; {
		switch tex[pos] {
		case '%':
			if !isEscaped(tex, pos) {
				for pos < end && tex[pos] != '\n' {
					pos++
				}
				continue
			}
		case '\\':
			if pos+1 < end && isCommandStart(tex[pos+1]) {
				return pos, true
			}
			pos += 2
			continue
		}
		pos++
	}
	return 0, false
}

func readCommand(tex string, start, end int) (string, int) {
	pos := start + 1
	if pos >= end {
		return "", pos
	}
	if isCommandStart(tex[pos]) {
		begin := pos
		for pos < end && isCommandStart(tex[pos]) {
			pos++
		}
		return tex[begin:pos], pos
	}
	return tex[pos : pos+1], pos + 1
}

func balancedGroupEnd(tex string, open, end int) (int, error) {
	depth := 0
	for pos := open; pos < end; pos++ {
		switch tex[pos] {
		case '\\':
			pos++
		case '%':
			if !isEscaped(tex, pos) {
				for pos < end && tex[pos] != '\n' {
					pos++
				}
			}
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return pos, nil
			}
		}
	}
	return 0, fmt.Errorf("unclosed brace group")
}

func isEscaped(tex string, pos int) bool {
	backslashes := 0
	for i := pos - 1; i >= 0 && tex[i] == '\\'; i-- {
		backslashes++
	}
	return backslashes%2 == 1
}

func skipSpace(tex string, pos, end int) int {
	for pos < end && unicode.IsSpace(rune(tex[pos])) {
		pos++
	}
	return pos
}

func isCommandStart(char byte) bool {
	return (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z')
}
