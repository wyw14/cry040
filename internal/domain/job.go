package domain

import (
	"errors"
	"sync"
)

type JobState string

const (
	Queued     JobState = "queued"
	Running    JobState = "running"
	Cancelling JobState = "cancelling"
	Succeeded  JobState = "succeeded"
	Failed     JobState = "failed"
	Cancelled  JobState = "cancelled"
)

var ErrJobTerminal = errors.New("scan job already terminal")

type ScanJob struct {
	mu    sync.Mutex
	ID    string
	State JobState
	Error string
}

func (j *ScanJob) Start() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.State != Queued {
		return ErrJobTerminal
	}
	j.State = Running
	return nil
}
func (j *ScanJob) Cancel() {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.State == Queued {
		j.State = Cancelled
	} else if j.State == Running {
		j.State = Cancelling
	}
}
func (j *ScanJob) Complete(scanErr error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.State == Cancelling || j.State == Cancelled {
		j.State = Cancelled
		return
	}
	if scanErr != nil {
		j.State = Failed
		j.Error = scanErr.Error()
		return
	}
	j.State = Succeeded
}
func (j *ScanJob) Snapshot() JobState { j.mu.Lock(); defer j.mu.Unlock(); return j.State }

type Finding struct {
	RuleID, File     string
	Line             int
	Evidence, Status string
}

func RegressionDiff(expected, actual []Finding) (missing, unexpected []Finding) {
	key := func(f Finding) string {
		return f.RuleID + "\x00" + f.File + "\x00" + string(rune(f.Line)) + "\x00" + f.Evidence
	}
	expectedSet := map[string]Finding{}
	actualSet := map[string]Finding{}
	for _, f := range expected {
		expectedSet[key(f)] = f
	}
	for _, f := range actual {
		actualSet[key(f)] = f
	}
	for k, f := range expectedSet {
		if _, ok := actualSet[k]; !ok {
			missing = append(missing, f)
		}
	}
	for k, f := range actualSet {
		if _, ok := expectedSet[k]; !ok {
			unexpected = append(unexpected, f)
		}
	}
	return
}
