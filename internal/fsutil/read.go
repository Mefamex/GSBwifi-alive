package fsutil

import (
	"fmt"
	"io"
	"os"
)

// ReadFileBounded opens path without following a symlink, verifies it is a
// regular file (rejecting FIFOs, devices, and directories), and reads at most
// maxBytes. If the file is larger than maxBytes, an error is returned.
func ReadFileBounded(path string, maxBytes int64) ([]byte, error) {
	if maxBytes <= 0 {
		return nil, fmt.Errorf("invalid read limit %d", maxBytes)
	}
	f, err := OpenNoFollow(path, os.O_RDONLY, 0)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("refusing non-regular file %s", path)
	}
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("file %s exceeds size limit (%d bytes)", path, maxBytes)
	}
	return data, nil
}
