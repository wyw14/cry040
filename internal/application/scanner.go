package application

import (
	"context"
	"errors"
	"github.com/wyw14/cry040/internal/domain"
	"io/fs"
	"path/filepath"
	"strings"
)

var ErrUnsafeSample = errors.New("sample project contains unsafe path or link")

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
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	err := s.source.Walk(ctx, func(path string, info fs.FileInfo, walkErr error) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if walkErr != nil {
			return walkErr
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			return ErrUnsafeSample
		}
		clean := filepath.Clean(path)
		rel, err := filepath.Rel(s.root, clean)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return ErrUnsafeSample
		}
		if info.IsDir() {
			return nil
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		body, err := s.source.Read(ctx, clean)
		if err != nil {
			return err
		}
		for _, rule := range s.rules {
			if err := ctx.Err(); err != nil {
				return err
			}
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
	if err == nil {
		err = ctx.Err()
	}
	return findings, err
}
