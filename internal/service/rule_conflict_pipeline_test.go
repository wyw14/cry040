package service

import (
	"github.com/wyw14/cry040/internal/domain"
	"testing"
)

func TestRuleConflictPipelineService(t *testing.T) {
	rules := []domain.Rule{
		{ID: "todo-upper", Language: "Go", Strategy: domain.Regex, Pattern: "TODO\\("},
		{ID: "todo-lower", Language: "go", Strategy: domain.Regex, Pattern: "TODO\\("},
	}
	conflicts := DuplicatePatterns(rules)
	if len(conflicts) != 1 || conflicts[0].Left != "todo-upper" || conflicts[0].Right != "todo-lower" {
		t.Fatalf("conflicts=%+v", conflicts)
	}
}
