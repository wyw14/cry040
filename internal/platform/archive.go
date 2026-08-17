package platform

import (
	"archive/zip"
	"errors"
	"fmt"
	"github.com/wyw14/cry040/internal/domain"
	"io"
	"path/filepath"
	"strings"
)

func RegressionRows(findings []domain.Finding) []string {
	rows := []string{}
	seen := map[string]bool{}
	for _, finding := range findings {
		key := finding.RuleID + "\x00" + finding.File
		if seen[key] {
			continue
		}
		seen[key] = true
		rows = append(rows, fmt.Sprintf("%s,%s,%d,%s", finding.RuleID, finding.File, finding.Line, finding.Evidence))
	}
	return rows
}

func ValidateArchive(files []*zip.File, max int64) error {
	var total int64
	for _, f := range files {
		clean := filepath.Clean(f.Name)
		if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
			return errors.New("archive path traversal")
		}
		if f.Mode()&0o120000 == 0o120000 {
			return errors.New("archive symlink rejected")
		}
		total += int64(f.UncompressedSize64)
		if total > max {
			return io.ErrUnexpectedEOF
		}
	}
	return nil
}
