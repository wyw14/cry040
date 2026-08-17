package application

import (
	"context"
	"github.com/wyw14/cry040/internal/domain"
	"io/fs"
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
func TestRegressionMultiplicityPipelineScanner(t *testing.T) {
	rule := domain.Rule{ID: "todo", State: domain.Published, Strategy: domain.Marker, Marker: "TODO"}
	scanner := NewScanner(fakeSource{path: "root/fixture.go", mode: 0}, "root", []domain.Rule{rule})
	findings, err := scanner.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 1 {
		t.Fatalf("findings=%+v", findings)
	}
	rule.Marker = "O"
	scanner = NewScanner(fakeSource{path: "root/fixture.go", mode: 0}, "root", []domain.Rule{rule})
	findings, err = scanner.Run(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(findings) != 2 {
		t.Fatalf("duplicate matches collapsed: %+v", findings)
	}
}
