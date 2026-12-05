package main

import (
	"fmt"
	"regexp"
	"strings"
)

var commonSkillTerms = []string{
	"ansible", "angular", "anthropic", "aws", "azure", "c++", "c#", "circleci",
	"cloudflare", "docker", "django", "elixir", "elasticsearch", "express",
	"fastapi", "flask", "gcp", "gemini", "github", "github actions", "gitlab",
	"go", "golang", "graphql", "grpc", "haskell", "java", "javascript",
	"jenkins", "kotlin", "kubernetes", "laravel", "linux", "llm", "machine learning",
	"mongodb", "mysql", "next.js", "nlp", "node.js", "openai", "php", "postgresql",
	"python", "rails", "react", "redis", "rest", "ruby", "rust", "scala", "svelte",
	"swift", "terraform", "typescript", "vue",
}

// validateKnownSkills blocks common technical terms that do not occur in the
// source units or the user's facts. The model prompt remains responsible for
// avoiding unsupported claims outside this maintained technology vocabulary.
func validateKnownSkills(edits []UnitEdit, units []EditableUnit, facts string) error {
	var source strings.Builder
	source.WriteString(facts)
	for _, unit := range units {
		source.WriteByte(' ')
		source.WriteString(unit.Text)
	}
	sourceText := source.String()
	for _, edit := range edits {
		for _, term := range commonSkillTerms {
			if hasTerm(edit.Text, term) && !hasTerm(sourceText, term) {
				return fmt.Errorf("edit for %q introduces unsupported skill %q", edit.ID, term)
			}
		}
	}
	return nil
}

func hasTerm(text, term string) bool {
	pattern := `(?i)(^|[^[:alnum:]])` + regexp.QuoteMeta(term) + `($|[^[:alnum:]])`
	matched, _ := regexp.MatchString(pattern, text)
	return matched
}
