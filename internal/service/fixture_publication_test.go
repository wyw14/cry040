package service

import (
	"github.com/wyw14/cry040/internal/domain"
	"testing"
)

func TestFixturePublicationPipelineService(t *testing.T) {
	rule := domain.Rule{ID: "marker-review", Language: "go", Severity: 4, Strategy: domain.Marker, Marker: "FIXME", Fixtures: []domain.Fixture{{Source: "FIXME FIXME", Expected: 1}}}
	if err := ValidatePublishBatch([]domain.Rule{rule}); err == nil {
		t.Fatal("batch validation ignored the fixture hit count")
	}
}
