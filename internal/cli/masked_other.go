//go:build !linux && !darwin && !windows

package cli

import "errors"

// echoOff is not implemented here; the caller falls back to a silent read.
func echoOff(int) (func(), error) { return nil, errors.New("unsupported") }
