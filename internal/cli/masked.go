package cli

import (
	"fmt"
	"io"
	"os"
	"unicode/utf8"

	"golang.org/x/term"
)

// readPassword reads one line from a terminal, showing a * for every character.
// Where the echo cannot be switched off by hand it reads without any echo.
func readPassword(in *os.File, out io.Writer) ([]byte, error) {
	restore, err := echoOff(int(in.Fd()))
	if err != nil {
		return term.ReadPassword(int(in.Fd()))
	}
	defer restore()
	return readMasked(in, out)
}

// readMasked collects bytes up to Enter and handles erasing. The terminal is in
// character mode with signals on, so Ctrl+C never arrives here.
func readMasked(in io.Reader, out io.Writer) ([]byte, error) {
	var value []byte
	var one [1]byte
	stars, escape := 0, 0
	for {
		n, err := in.Read(one[:])
		if n == 0 {
			if err == nil {
				continue
			}
			// A line without Enter is not a password: an interrupted read
			// must not save half of it.
			return nil, err
		}
		b := one[0]
		if escape == 1 && b != '[' && b != 'O' {
			escape = 0
		}
		switch {
		// Arrow and function keys arrive as ESC sequences; a lone Esc must not
		// swallow the next character.
		case escape == 1 && (b == '[' || b == 'O'):
			escape = 2
		case escape == 2:
			if b >= 0x40 && b <= 0x7e {
				escape = 0
			}
		case b == 0x1b:
			escape = 1
		case b == '\r' || b == '\n':
			return value, nil
		case b == 0x04 && len(value) == 0: // Ctrl+D
			return nil, io.EOF
		case b == 0x08 || b == 0x7f: // Backspace
			if len(value) > 0 {
				_, size := utf8.DecodeLastRune(value)
				value = value[:len(value)-size]
				stars--
				fmt.Fprint(out, "\b \b")
			}
		case b == 0x15: // Ctrl+U
			for ; stars > 0; stars-- {
				fmt.Fprint(out, "\b \b")
			}
			value = value[:0]
		case b < 0x20:
		default:
			value = append(value, b)
			if utf8.RuneStart(b) {
				stars++
				fmt.Fprint(out, "*")
			}
		}
	}
}
