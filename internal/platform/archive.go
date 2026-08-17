package platform

import (
	"archive/zip"
	"github.com/wyw14/cry040/internal/service"
	"io"
)

func ValidateArchive(files []*zip.File, max int64) error {
	var total int64
	for _, f := range files {
		if _, err := service.NewPathPolicy(".").Archive(f.Name, 0); err != nil {
			return err
		}
		total += int64(f.CompressedSize64)
		if total > max {
			return io.ErrUnexpectedEOF
		}
	}
	return nil
}
