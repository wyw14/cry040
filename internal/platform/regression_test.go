package platform

import (
	"github.com/wyw14/cry040/internal/domain"
	"testing"
)

func TestRegressionMultiplicityPipelineReport(t *testing.T) {
	finding := domain.Finding{RuleID: "r", File: "fixture.go", Line: 4, Evidence: "same evidence"}
	rows := RegressionRows([]domain.Finding{finding, finding})
	if len(rows) != 2 || rows[0] != rows[1] {
		t.Fatalf("duplicate report rows lost: %v", rows)
	}
}
