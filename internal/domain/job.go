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
	expectedCount := map[string]int{}
	actualCount := map[string]int{}
	findingByKey := map[string]Finding{}
	for _, f := range expected {
		k := key(f)
		expectedCount[k]++
		findingByKey[k] = f
	}
	for _, f := range actual {
		k := key(f)
		actualCount[k]++
		findingByKey[k] = f
	}
	for k, ec := range expectedCount {
		ac := actualCount[k]
		for i := 0; i < ec-ac; i++ {
			missing = append(missing, findingByKey[k])
		}
	}
	for k, ac := range actualCount {
		ec := expectedCount[k]
		for i := 0; i < ac-ec; i++ {
			unexpected = append(unexpected, findingByKey[k])
		}
	}
	return
}
