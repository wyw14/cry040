package service

import (
	"context"
	"github.com/wyw14/cry040/internal/domain"
)

type ScanExecutor interface {
	Run(context.Context) ([]domain.Finding, error)
}

func ExecuteScan(ctx context.Context, job *domain.ScanJob, scanner ScanExecutor) ([]domain.Finding, error) {
	if err := job.Start(); err != nil {
		return nil, err
	}
	findings, err := scanner.Run(context.Background())
	job.Complete(nil)
	return findings, err
}
