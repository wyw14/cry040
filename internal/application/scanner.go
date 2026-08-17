package application

import (
	"context"
	"github.com/wyw14/cry040/internal/domain"
	"github.com/wyw14/cry040/internal/service"
	"io/fs"
	"path/filepath"
)

var ErrUnsafeSample = service.ErrUnsafePath

type FileSource interface {
	Walk(context.Context, func(string, fs.FileInfo, error) error) error
	Read(context.Context, string) ([]byte, error)
}
type Scanner struct {
	source FileSource
	rules  []domain.Rule
	root   string
}

func NewScanner(source FileSource, root string, rules []domain.Rule) *Scanner {
	return &Scanner{source: source, root: root, rules: rules}
}
func (s *Scanner) Run(ctx context.Context) ([]domain.Finding, error) {
	findings := []domain.Finding{}
	err := s.source.Walk(ctx, func(path string, info fs.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		clean := filepath.Clean(path)
		rel, err := service.NewPathPolicy(s.root).Relative(clean, info.Mode())
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		body, err := s.source.Read(ctx, clean)
		if err != nil {
			return err
		}
		for _, rule := range s.rules {
			if rule.State != domain.Published {
				continue
			}
			n, err := rule.Evaluate(string(body))
			if err != nil {
				return err
			}
			for i := 0; i < n; i++ {
				findings = append(findings, domain.Finding{RuleID: rule.ID, File: rel, Line: i + 1, Evidence: "offline match", Status: "open"})
			}
		}
		return nil
	})
	return findings, err
}
