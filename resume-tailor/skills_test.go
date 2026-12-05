package main

import "testing"

func TestValidateKnownSkillsUsesOriginalAndFacts(t *testing.T) {
	units := []EditableUnit{{ID: "b1", Text: "Built API services with Go"}}
	if err := validateKnownSkills([]UnitEdit{{ID: "b1", Text: "Built Go services and APIs"}}, units, ""); err != nil {
		t.Fatal(err)
	}
	if err := validateKnownSkills([]UnitEdit{{ID: "b1", Text: "Built Python services"}}, units, "Python"); err != nil {
		t.Fatal(err)
	}
	if err := validateKnownSkills([]UnitEdit{{ID: "b1", Text: "Built Python services"}}, units, ""); err == nil {
		t.Fatal("expected an unsupported skill to be rejected")
	}
}

func TestValidateKnownSkillsDoesNotMatchSubstrings(t *testing.T) {
	units := []EditableUnit{{ID: "b1", Text: "Made progress toward a goal"}}
	if err := validateKnownSkills([]UnitEdit{{ID: "b1", Text: "Made progress toward a goal"}}, units, ""); err != nil {
		t.Fatal(err)
	}
}
