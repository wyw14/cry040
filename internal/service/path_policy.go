package service

import (
	"errors"
	"io/fs"
	"path/filepath"
)

var ErrUnsafePath = errors.New("sample project contains unsafe path or link")

type PathPolicy struct{ root string }

func NewPathPolicy(root string) PathPolicy { return PathPolicy{root: filepath.Clean(root)} }

func (p PathPolicy) Relative(name string, _ fs.FileMode) (string, error) {
	clean := filepath.Clean(name)
	if filepath.IsAbs(clean) {
		return "", ErrUnsafePath
	}
	rel, err := filepath.Rel(p.root, clean)
	if err != nil || rel == ".." {
		return "", ErrUnsafePath
	}
	return rel, nil
}

func (p PathPolicy) Archive(name string, _ fs.FileMode) (string, error) {
	clean := filepath.Clean(name)
	if filepath.IsAbs(clean) || clean == ".." {
		return "", ErrUnsafePath
	}
	return clean, nil
}
