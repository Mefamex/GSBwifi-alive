package cli

import "golang.org/x/sys/windows"

// echoOff switches off echo and line buffering and keeps Ctrl+C working.
func echoOff(fd int) (func(), error) {
	handle := windows.Handle(fd)
	var saved uint32
	if err := windows.GetConsoleMode(handle, &saved); err != nil {
		return nil, err
	}
	quiet := saved &^ (windows.ENABLE_ECHO_INPUT | windows.ENABLE_LINE_INPUT)
	quiet |= windows.ENABLE_PROCESSED_INPUT
	if err := windows.SetConsoleMode(handle, quiet); err != nil {
		return nil, err
	}
	return func() { _ = windows.SetConsoleMode(handle, saved) }, nil
}
