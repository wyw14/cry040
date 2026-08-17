package repository

import (
	"context"
	"errors"
	"github.com/wyw14/cry040/internal/domain"
	"testing"
)

func TestRuleConflictPipelineRepository(t *testing.T) {
	repo := NewRulesMemory()
	rules := []domain.Rule{
		{ID: "todo-upper", Language: "Go", Strategy: domain.Regex, Pattern: "TODO\\("},
		{ID: "todo-lower", Language: "go", Strategy: domain.Regex, Pattern: "TODO\\("},
	}
	if err := repo.Publish(context.Background(), "quality", 0, rules); !errors.Is(err, domain.ErrRuleConflict) {
		t.Fatalf("publish err=%v", err)
	}
	if got := repo.List(context.Background(), "quality"); len(got) != 0 {
		t.Fatalf("conflicting rules persisted: %+v", got)
	}
}
