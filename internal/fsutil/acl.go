package fsutil

import (
	"errors"
	"strings"
)

// ICACLSArgs builds the argument list for Windows icacls to restrict path to
// read/write for username only, removing inherited ACEs. Kept platform-neutral
// so argument construction is unit-tested on every OS.
func ICACLSArgs(path, username string) ([]string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, errors.New("acl: file path is empty")
	}
	if strings.HasPrefix(path, "/") {
		return nil, errors.New("acl: file path must not start with /")
	}
	username = strings.TrimSpace(username)
	if username == "" {
		return nil, errors.New("acl: USERNAME is empty")
	}
	return []string{path, "/inheritance:r", "/grant:r", username + ":R,W"}, nil
}
