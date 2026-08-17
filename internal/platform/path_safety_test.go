package platform

import (
	"archive/zip"
	"io/fs"
	"testing"
)

func archiveEntry(name string, mode fs.FileMode, compressed, uncompressed uint64) *zip.File {
	header := zip.FileHeader{Name: name, CompressedSize64: compressed, UncompressedSize64: uncompressed}
	header.SetMode(mode)
	return &zip.File{FileHeader: header}
}

func TestSamplePathSafetyPipelineArchive(t *testing.T) {
	cases := []*zip.File{
		archiveEntry("../escape.go", 0o644, 1, 1),
		archiveEntry("..\\escape.go", 0o644, 1, 1),
		archiveEntry("link.go", fs.ModeSymlink|0o777, 1, 1),
	}
	for _, entry := range cases {
		if err := ValidateArchive([]*zip.File{entry}, 1024); err == nil {
			t.Fatalf("unsafe archive entry accepted: %q mode=%v", entry.Name, entry.Mode())
		}
	}
	if err := ValidateArchive([]*zip.File{archiveEntry("large.go", 0o644, 1, 4096)}, 1024); err == nil {
		t.Fatal("uncompressed archive size limit bypassed")
	}
}
