package service

import (
	"errors"
	"io/fs"
	"path"
	"path/filepath"
	"strings"
)

var ErrUnsafePath = errors.New("sample project contains unsafe path or link")

type PathPolicy struct{ root string }

func NewPathPolicy(root string) PathPolicy { return PathPolicy{root: filepath.Clean(root)} }

func (p PathPolicy) Relative(name string, mode fs.FileMode) (string, error) {
	if mode&fs.ModeSymlink != 0 {
		return "", ErrUnsafePath
	}
	clean := filepath.Clean(name)
	if filepath.IsAbs(clean) {
		return "", ErrUnsafePath
	}
	rel, err := filepath.Rel(p.root, clean)
	if err != nil {
		return "", ErrUnsafePath
	}
	relSlash := filepath.ToSlash(rel)
	if relSlash == ".." || strings.HasPrefix(relSlash, "../") {
		return "", ErrUnsafePath
	}
	return rel, nil
}

func (p PathPolicy) Archive(name string, mode fs.FileMode) (string, error) {
	if mode&fs.ModeSymlink != 0 {
		return "", ErrUnsafePath
	}
	normalized := strings.ReplaceAll(name, `\`, "/")
	clean := path.Clean(normalized)
	if path.IsAbs(clean) || clean == "." || clean == ".." {
		return "", ErrUnsafePath
	}
	for _, part := range strings.Split(clean, "/") {
		if part == ".." {
			return "", ErrUnsafePath
		}
	}
	return clean, nil
}
