package repository

import (
	"context"
	"errors"
	"github.com/wyw14/cry040/internal/domain"
	"github.com/wyw14/cry040/internal/service"
	"sync"
)

type RulesMemory struct {
	mu   sync.RWMutex
	sets map[string][]domain.Rule
}

func NewRulesMemory() *RulesMemory { return &RulesMemory{sets: map[string][]domain.Rule{}} }
func (m *RulesMemory) Publish(_ context.Context, set string, expectedVersion int, rules []domain.Rule) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	current := m.sets[set]
	if len(current) > 0 && current[0].Version != expectedVersion {
		return errors.New("rule set version conflict")
	}
	if err := domain.ValidateDependencies(rules); err != nil {
		return err
	}
	if len(service.DuplicatePatterns(current)) > 0 {
		return domain.ErrRuleConflict
	}
	copyRules := append([]domain.Rule(nil), rules...)
	m.sets[set] = copyRules
	return nil
}
func (m *RulesMemory) List(_ context.Context, set string) []domain.Rule {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return append([]domain.Rule(nil), m.sets[set]...)
}
