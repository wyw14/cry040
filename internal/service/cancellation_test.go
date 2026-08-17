package service

import (
	"context"
	"errors"
	"github.com/wyw14/cry040/internal/domain"
	"testing"
	"time"
)

type cancellationExecutor struct{ started chan struct{} }

func (e cancellationExecutor) Run(ctx context.Context) ([]domain.Finding, error) {
	close(e.started)
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-time.After(50 * time.Millisecond):
		return nil, nil
	}
}

func TestCancellationTerminalPipelineRunner(t *testing.T) {
	job := &domain.ScanJob{ID: "job-1", State: domain.Queued}
	ctx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		_, err := ExecuteScan(ctx, job, cancellationExecutor{started: started})
		done <- err
	}()
	<-started
	job.Cancel()
	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("runner err=%v", err)
	}
	if state := job.Snapshot(); state != domain.Cancelled {
		t.Fatalf("cancelled runner ended as %s", state)
	}
}
