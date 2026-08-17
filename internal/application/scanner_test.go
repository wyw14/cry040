package application

import (
	"context"
	"errors"
	"github.com/wyw14/cry040/internal/domain"
	"io/fs"
	"path/filepath"
	"testing"
	"time"
)

type fakeInfo struct {
	name string
	mode fs.FileMode
}

func (f fakeInfo) Name() string       { return f.name }
func (f fakeInfo) Size() int64        { return 0 }
func (f fakeInfo) Mode() fs.FileMode  { return f.mode }
func (f fakeInfo) ModTime() time.Time { return time.Time{} }
func (f fakeInfo) IsDir() bool        { return f.mode.IsDir() }
func (f fakeInfo) Sys() any           { return nil }

type fakeSource struct {
	path string
	mode fs.FileMode
}

func (f fakeSource) Walk(_ context.Context, fn func(string, fs.FileInfo, error) error) error {
	return fn(f.path, fakeInfo{name: "link", mode: f.mode}, nil)
}
func (f fakeSource) Read(context.Context, string) ([]byte, error) { return []byte("TODO"), nil }
func TestScannerRejectsSymlinkWithoutReadingOrExecutingIt(t *testing.T) {
	s := NewScanner(fakeSource{path: "root/link", mode: fs.ModeSymlink}, "root", []domain.Rule{})
	if _, err := s.Run(context.Background()); err != ErrUnsafeSample {
		t.Fatalf("err=%v", err)
	}
}

type guardedSource struct {
	path  string
	mode  fs.FileMode
	reads *int
}

func (f guardedSource) Walk(_ context.Context, fn func(string, fs.FileInfo, error) error) error {
	return fn(f.path, fakeInfo{name: "sample", mode: f.mode}, nil)
}
func (f guardedSource) Read(context.Context, string) ([]byte, error) {
	*f.reads++
	return []byte("TODO"), nil
}

func TestSamplePathSafetyPipelineScanner(t *testing.T) {
	cases := []struct {
		name string
		path string
		mode fs.FileMode
	}{
		{name: "symlink", path: "root/link.go", mode: fs.ModeSymlink},
		{name: "parent escape", path: filepath.Join("root", "..", "outside.go"), mode: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reads := 0
			scanner := NewScanner(guardedSource{path: tc.path, mode: tc.mode, reads: &reads}, "root", nil)
			if _, err := scanner.Run(context.Background()); !errors.Is(err, ErrUnsafeSample) {
				t.Fatalf("err=%v", err)
			}
			if reads != 0 {
				t.Fatalf("unsafe entry was read %d times", reads)
			}
		})
	}
}
