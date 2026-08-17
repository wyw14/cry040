package service

import (
	"github.com/wyw14/cry040/internal/domain"
	"sort"
)

type Conflict struct{ Left, Right string }

func ValidatePublishBatch(rules []domain.Rule) error {
	return domain.ValidateDependencies(rules)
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
