package service

import (
	"errors"
	"io/fs"
	"path"
	"path/filepath"
	"strings"
)

var ErrUnsafePath = errors.New("sample project contains unsafe path or link")

type PathPolicy struct {
	root    string
	rootAbs string
}

func NewPathPolicy(root string) PathPolicy {
	clean := filepath.Clean(root)
	abs, err := filepath.Abs(clean)
	if err != nil {
		abs = clean
	}
	return PathPolicy{root: clean, rootAbs: filepath.Clean(abs)}
}

func (p PathPolicy) Relative(name string, mode fs.FileMode) (string, error) {
	if mode&fs.ModeSymlink != 0 || containsNUL(name) {
		return "", ErrUnsafePath
	}
	clean := filepath.Clean(name)
	abs, err := filepath.Abs(clean)
	if err != nil {
		return "", ErrUnsafePath
	}
	rel, err := filepath.Rel(p.rootAbs, filepath.Clean(abs))
	if err != nil || escapesRoot(rel) {
		return "", ErrUnsafePath
	}
	if rel == "." && mode.IsRegular() {
		return "", ErrUnsafePath
	}
	return filepath.ToSlash(rel), nil
}

func (p PathPolicy) Archive(name string, mode fs.FileMode) (string, error) {
	if mode&fs.ModeSymlink != 0 || containsNUL(name) {
		return "", ErrUnsafePath
	}
	portable := strings.ReplaceAll(name, "\\", "/")
	if portable == "" || strings.HasPrefix(portable, "/") || hasVolumePrefix(portable) {
		return "", ErrUnsafePath
	}
	clean := path.Clean(portable)
	if clean == "." || escapesArchive(clean) {
		return "", ErrUnsafePath
	}
	for _, segment := range strings.Split(clean, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return "", ErrUnsafePath
		}
	}
	return clean, nil
}

func containsNUL(value string) bool { return strings.IndexByte(value, 0) >= 0 }

func escapesRoot(rel string) bool {
	return rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel)
}

func escapesArchive(clean string) bool {
	return clean == ".." || strings.HasPrefix(clean, "../")
}

func hasVolumePrefix(name string) bool {
	if strings.HasPrefix(name, "//") {
		return true
	}
	return len(name) >= 2 && ((name[0] >= 'A' && name[0] <= 'Z') || (name[0] >= 'a' && name[0] <= 'z')) && name[1] == ':'
}
