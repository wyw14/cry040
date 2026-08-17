package service

import (
	"io/fs"
	"testing"
)

func TestSamplePathSafetyPipelinePolicy(t *testing.T) {
	policy := NewPathPolicy("root")
	if _, err := policy.Relative("root/link.go", fs.ModeSymlink); err == nil {
		t.Fatal("filesystem symlink accepted")
	}
	if _, err := policy.Archive("..\\escape.go", 0); err == nil {
		t.Fatal("portable archive traversal accepted")
	}
}
