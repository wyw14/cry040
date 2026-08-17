package domain

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

type RuleState string

const (
	Draft     RuleState = "draft"
	Approved  RuleState = "approved"
	Published RuleState = "published"
	Disabled  RuleState = "disabled"
)

type Strategy string

const (
	Regex  Strategy = "regex"
	Marker Strategy = "marker"
	Window Strategy = "window"
)

var (
	ErrInvalidRule     = errors.New("rule syntax or fixture validation failed")
	ErrDependencyCycle = errors.New("rule dependency cycle")
	ErrNotApproved     = errors.New("rule must be approved before publish")
)

type Fixture struct {
	Source   string
	Expected int
}
type Rule struct {
	ID, SetID, Language, Pattern, Marker string
	Version                              int
	Severity                             int
	Strategy                             Strategy
	State                                RuleState
	Dependencies                         []string
	Fixtures                             []Fixture
}

func (r Rule) Evaluate(source string) (int, error) {
	switch r.Strategy {
	case Regex:
		rx, err := regexp.Compile(r.Pattern)
		if err != nil {
			return 0, err
		}
		return len(rx.FindAllStringIndex(source, -1)), nil
	case Marker:
		return strings.Count(source, r.Marker), nil
	case Window:
		terms := strings.Fields(r.Pattern)
		hits := 0
		for _, line := range strings.Split(source, "\n") {
			ok := true
			for _, term := range terms {
				if !strings.Contains(line, term) {
					ok = false
					break
				}
			}
			if ok {
				hits++
			}
		}
		return hits, nil
	default:
		return 0, ErrInvalidRule
	}
}
func (r Rule) ValidateFixtures() error {
	for _, f := range r.Fixtures {
		got, err := r.Evaluate(f.Source)
		if err != nil {
			return fmt.Errorf("%w: rule %s fixture evaluation: %v", ErrInvalidRule, r.ID, err)
		}
		if got != f.Expected {
			return fmt.Errorf("%w: rule %s fixture hit count mismatch: got %d expected %d", ErrInvalidRule, r.ID, got, f.Expected)
		}
	}
	return nil
}
func ValidateRuleSet(rules []Rule) error {
	for _, r := range rules {
		if err := r.Validate(); err != nil {
			return err
		}
	}
	return ValidateDependencies(rules)
}
func (r Rule) Validate() error {
	if r.ID == "" || r.Language == "" || r.Severity < 1 || r.Severity > 5 {
		return ErrInvalidRule
	}
	return r.ValidateFixtures()
}
func (r *Rule) Publish() error {
	if r.State != Approved {
		return ErrNotApproved
	}
	if err := r.Validate(); err != nil {
		return err
	}
	r.State = Published
	r.Version++
	return nil
}
func ValidateDependencies(rules []Rule) error {
	graph := map[string][]string{}
	for _, r := range rules {
		graph[r.ID] = append([]string(nil), r.Dependencies...)
	}
	state := map[string]uint8{}
	var visit func(string) error
	visit = func(id string) error {
		if state[id] == 1 {
			return ErrDependencyCycle
		}
		if state[id] == 2 {
			return nil
		}
		state[id] = 1
		for _, next := range graph[id] {
			if err := visit(next); err != nil {
				return err
			}
		}
		state[id] = 2
		return nil
	}
	ids := make([]string, 0, len(graph))
	for id := range graph {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if err := visit(id); err != nil {
			return err
		}
	}
	return nil
}
