package application

import (
	"context"
	"errors"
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

type cancelWalkSource struct {
	started chan struct{}
	release chan struct{}
	reads   int
}

func (f *cancelWalkSource) Walk(_ context.Context, fn func(string, fs.FileInfo, error) error) error {
	close(f.started)
	<-f.release
	return fn("root/sample.go", fakeInfo{name: "sample.go", mode: 0}, nil)
}
func (f *cancelWalkSource) Read(context.Context, string) ([]byte, error) {
	f.reads++
	return []byte("TODO"), nil
}

func TestCancellationTerminalPipelineScanner(t *testing.T) {
	source := &cancelWalkSource{started: make(chan struct{}), release: make(chan struct{})}
	scanner := NewScanner(source, "root", []domain.Rule{{ID: "todo", State: domain.Published, Strategy: domain.Marker, Marker: "TODO"}})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := scanner.Run(ctx)
		done <- err
	}()
	<-source.started
	cancel()
	close(source.release)
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("scan err=%v", err)
	}
	if source.reads != 0 {
		t.Fatalf("scanner read %d files after cancellation", source.reads)
	}
}
