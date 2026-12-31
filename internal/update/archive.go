package update

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"encoding/hex"
	"fmt"
	"io"
	"path"
	"strings"
)

func parseChecksum(content, assetName string) (string, error) {
	found := ""
	for _, line := range strings.Split(content, "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) < 2 {
			continue
		}
		name := strings.TrimPrefix(fields[1], "*")
		if name == assetName {
			if found != "" {
				return "", fmt.Errorf("duplicate sha256 entry for %s", assetName)
			}
			if len(fields[0]) != 64 {
				return "", fmt.Errorf("invalid sha256 length for %s", assetName)
			}
			if _, err := hex.DecodeString(fields[0]); err != nil {
				return "", fmt.Errorf("invalid sha256 hex for %s", assetName)
			}
			found = strings.ToLower(fields[0])
		}
	}
	if found == "" {
		return "", fmt.Errorf("checksums.txt has no entry for %s", assetName)
	}
	return found, nil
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
