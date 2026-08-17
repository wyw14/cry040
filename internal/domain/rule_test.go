package domain

import (
	"errors"
	"testing"
)

func TestPublishRequiresValidFixtures(t *testing.T) {
	r := Rule{ID: "no-todo", Language: "go", Severity: 3, Strategy: Regex, Pattern: "TODO\\(", State: Approved, Fixtures: []Fixture{{Source: "// TODO", Expected: 1}}}
	if !errors.Is(r.Publish(), ErrInvalidRule) {
		t.Fatalf("got %v", r.State)
	}
}
func TestDependencyCycleIsRejected(t *testing.T) {
	rules := []Rule{{ID: "a", Dependencies: []string{"b"}}, {ID: "b", Dependencies: []string{"c"}}, {ID: "c", Dependencies: []string{"a"}}}
	if !errors.Is(ValidateDependencies(rules), ErrDependencyCycle) {
		t.Fatal("cycle accepted")
	}
}
func TestCancelledJobCannotBecomeSucceeded(t *testing.T) {
	j := ScanJob{ID: "j", State: Queued}
	if err := j.Start(); err != nil {
		t.Fatal(err)
	}
	j.Cancel()
	j.Complete(nil)
	if j.Snapshot() != Cancelled {
		t.Fatalf("state=%s", j.Snapshot())
	}
}
func TestRegressionDiffKeepsDuplicateExpectedHits(t *testing.T) {
	f := Finding{RuleID: "r", File: "a.go", Line: 2, Evidence: "x"}
	missing, unexpected := RegressionDiff([]Finding{f, f}, []Finding{f})
	if len(missing) != 1 || len(unexpected) != 0 {
		t.Fatalf("missing=%v unexpected=%v", missing, unexpected)
	}
}
func TestRegressionMultiplicityPipelineDomain(t *testing.T) {
	finding := Finding{RuleID: "r", File: "fixture.go", Line: 8, Evidence: "same marker"}
	missing, unexpected := RegressionDiff([]Finding{finding, finding, finding}, []Finding{finding})
	if len(missing) != 2 || len(unexpected) != 0 {
		t.Fatalf("missing=%v unexpected=%v", missing, unexpected)
	}
}
