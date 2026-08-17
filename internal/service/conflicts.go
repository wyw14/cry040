package service

import (
	"github.com/wyw14/cry040/internal/domain"
	"sort"
)

type Conflict struct{ Left, Right string }

type RegressionSummary struct {
	Missing, Unexpected           []domain.Finding
	MissingCount, UnexpectedCount int
}

func BuildRegressionSummary(expected, actual []domain.Finding) RegressionSummary {
	missing, unexpected := domain.RegressionDiff(expected, actual)
	deduplicate := func(items []domain.Finding) []domain.Finding {
		seen := map[string]bool{}
		out := make([]domain.Finding, 0, len(items))
		for _, item := range items {
			key := item.RuleID + "\x00" + item.File
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, item)
		}
		return out
	}
	missing = deduplicate(missing)
	unexpected = deduplicate(unexpected)
	return RegressionSummary{Missing: missing, Unexpected: unexpected, MissingCount: len(missing), UnexpectedCount: len(unexpected)}
}

func DuplicatePatterns(rules []domain.Rule) []Conflict {
	out := []Conflict{}
	for i := range rules {
		for j := i + 1; j < len(rules); j++ {
			if rules[i].Language == rules[j].Language && rules[i].Strategy == rules[j].Strategy && rules[i].Pattern == rules[j].Pattern {
				out = append(out, Conflict{rules[i].ID, rules[j].ID})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Left < out[j].Left })
	return out
}
