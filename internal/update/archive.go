package update

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

func parseChecksum(content, assetName string) (string, error) {
	for _, line := range strings.Split(content, "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) < 2 {
			continue
		}
		name := strings.TrimPrefix(fields[1], "*")
		if name == assetName {
			if len(fields[0]) != 64 {
				return "", fmt.Errorf("invalid sha256 length for %s", assetName)
			}
			if _, err := hex.DecodeString(fields[0]); err != nil {
				return "", fmt.Errorf("invalid sha256 hex for %s", assetName)
			}
			return strings.ToLower(fields[0]), nil
		}
	}
	return "", fmt.Errorf("checksums.txt has no entry for %s", assetName)
}

func extractBinary(archive []byte, assetName, binName string) ([]byte, error) {
	if strings.HasSuffix(assetName, ".zip") {
		return extractBinaryFromZip(archive, binName)
	}
	return extractBinaryFromTarGz(archive, binName)
}

func extractBinaryFromTarGz(archive []byte, binName string) ([]byte, error) {
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, fmt.Errorf("open gzip: %w", err)
	}
	defer func() { _ = gz.Close() }()
	tr := tar.NewReader(io.LimitReader(gz, maxDecompressedBytes))
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read tar: %w", err)
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		if path.Base(hdr.Name) != binName {
			continue
		}
		data, err := io.ReadAll(io.LimitReader(tr, maxArchiveBytes+1))
		if err != nil {
			return nil, fmt.Errorf("extract %s: %w", binName, err)
		}
		if int64(len(data)) > maxArchiveBytes {
			return nil, fmt.Errorf("binary %s exceeds size limit", binName)
		}
		return data, nil
	}
	return nil, fmt.Errorf("binary %s not found in archive", binName)
}

func extractBinaryFromZip(archive []byte, binName string) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return nil, fmt.Errorf("open zip: %w", err)
	}
	for _, f := range zr.File {
		normalized := strings.ReplaceAll(f.Name, `\`, "/")
		if !f.Mode().IsRegular() || path.Base(normalized) != binName {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("open %s: %w", binName, err)
		}
		data, readErr := io.ReadAll(io.LimitReader(rc, maxArchiveBytes+1))
		_ = rc.Close()
		if readErr != nil {
			return nil, fmt.Errorf("extract %s: %w", binName, readErr)
		}
		if int64(len(data)) > maxArchiveBytes {
			return nil, fmt.Errorf("binary %s exceeds size limit", binName)
		}
		return data, nil
	}
	return nil, fmt.Errorf("binary %s not found in archive", binName)
}

func replaceExecutable(targetPath string, binBytes []byte) error {
	dir := filepath.Dir(targetPath)
	tmp, err := os.CreateTemp(dir, ".gsbwifi-alive-update-*")
	if err != nil {
		return fmt.Errorf("stage update in %s: %w", dir, err)
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := tmp.Write(binBytes); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write update: %w", err)
	}
	if err := tmp.Chmod(0o755); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("chmod update: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close update: %w", err)
	}

	if runtime.GOOS == "windows" {
		sweepOldBackups(targetPath)
		oldPath := targetPath + ".old." + strconv.Itoa(os.Getpid())
		if err := os.Rename(targetPath, oldPath); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("backup current binary: %w", err)
		}
		if err := os.Rename(tmpPath, targetPath); err != nil {
			_ = os.Rename(oldPath, targetPath)
			return fmt.Errorf("replace binary: %w", err)
		}
		_ = os.Remove(oldPath)
		cleanup = false
		return nil
	}

	if err := os.Rename(tmpPath, targetPath); err != nil {
		return fmt.Errorf("replace binary: %w", err)
	}
	cleanup = false
	return nil
}

func sweepOldBackups(targetPath string) {
	matches, err := filepath.Glob(targetPath + ".old*")
	if err != nil {
		return
	}
	for _, m := range matches {
		_ = os.Remove(m)
	}
}
