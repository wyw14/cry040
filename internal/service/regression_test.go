package service

import (
	"github.com/wyw14/cry040/internal/domain"
	"testing"
)

func TestRegressionMultiplicityPipelineSummary(t *testing.T) {
	finding := domain.Finding{RuleID: "r", File: "fixture.go", Line: 3, Evidence: "duplicate"}
	summary := BuildRegressionSummary([]domain.Finding{finding, finding, finding}, []domain.Finding{finding})
	if summary.MissingCount != 2 || len(summary.Missing) != 2 || summary.UnexpectedCount != 0 {
		t.Fatalf("summary=%+v", summary)
	}
}
