package logx

import (
	"archive/zip"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func writeZip(outPath, supportText string, files []logFile, redactor *Redactor) error {
	dir := filepath.Dir(outPath)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create export directory: %w", err)
	}
	temp, err := os.CreateTemp(dir, ".gsbwifi-support-*.zip")
	if err != nil {
		return fmt.Errorf("create temporary export file: %w", err)
	}
	tempName := temp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tempName)
		}
	}()

	archive := zip.NewWriter(temp)
	if err := addZipEntry(archive, "summary.txt", []byte(supportText)); err != nil {
		_ = archive.Close()
		_ = temp.Close()
		return err
	}
	for _, file := range files {
		if err := addZipEntry(archive, "logs/"+file.Name, []byte(redactor.Redact(string(file.Content)))); err != nil {
			_ = archive.Close()
			_ = temp.Close()
			return err
		}
	}
	if err := archive.Close(); err != nil {
		_ = temp.Close()
		return fmt.Errorf("finalize export archive: %w", err)
	}
	if err := temp.Sync(); err != nil {
		_ = temp.Close()
		return fmt.Errorf("sync export archive: %w", err)
	}
	if err := temp.Close(); err != nil {
		return fmt.Errorf("close export archive: %w", err)
	}
	if err := os.Remove(outPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("replace existing export %s: %w", outPath, err)
	}
	if err := os.Rename(tempName, outPath); err != nil {
		return fmt.Errorf("write export %s: %w", outPath, err)
	}
	cleanup = false
	return nil
}

func addZipEntry(archive *zip.Writer, name string, content []byte) error {
	header := &zip.FileHeader{Name: name, Method: zip.Deflate}
	header.SetMode(0o600)
	writer, err := archive.CreateHeader(header)
	if err != nil {
		return fmt.Errorf("create archive entry %s: %w", name, err)
	}
	if _, err := writer.Write(content); err != nil {
		return fmt.Errorf("write archive entry %s: %w", name, err)
	}
	return nil
}
