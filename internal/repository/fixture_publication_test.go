package repository

import (
	"context"
	"github.com/wyw14/cry040/internal/domain"
	"testing"
)

func TestFixturePublicationPipelineRepository(t *testing.T) {
	repo := NewRulesMemory()
	rule := domain.Rule{ID: "no-debug", Language: "go", Severity: 3, Strategy: domain.Regex, Pattern: "debug", Fixtures: []domain.Fixture{{Source: "debug debug", Expected: 1}}}
	if err := repo.Publish(context.Background(), "quality", 0, []domain.Rule{rule}); err == nil {
		t.Fatal("repository persisted a rule set with mismatched fixtures")
	}
	if got := repo.List(context.Background(), "quality"); len(got) != 0 {
		t.Fatalf("rejected rules were persisted: %+v", got)
	}
}
