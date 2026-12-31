package logx

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// ErrNotConfirmed is returned when the user declines a support-bundle export.
var ErrNotConfirmed = errors.New("export cancelled")

// ExportOptions configures Export.
type ExportOptions struct {
	LogDir   string
	OutPath  string
	Level    string
	Yes      bool
	MaxBytes int64
	Summary  string
	Secrets  []string
	Literals []Literal
	Stdin    io.Reader
	Stdout   io.Writer
	Now      func() time.Time
}

type logFile struct {
	Name    string
	Content []byte
}

// Export builds an anonymised support bundle (zip) from the recent logs and
// the supplied summary. Unless Yes is set, it prints a preview and asks for
// confirmation on Stdin/Stdout.
func Export(opts ExportOptions) (string, error) {
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	maxBytes := opts.MaxBytes
	if maxBytes <= 0 {
		maxBytes = 10 * 1024 * 1024
	}

	redactor, err := NewRedactor(opts.Level, opts.Secrets)
	if err != nil {
		return "", err
	}
	for _, literal := range opts.Literals {
		redactor.AddLiteral(literal.Kind, literal.Value)
	}

	files, err := readLogFiles(opts.LogDir, maxBytes)
	if err != nil {
		return "", err
	}

	var bundle strings.Builder
	fmt.Fprintf(&bundle, "gsbwifi-alive support bundle\n")
	fmt.Fprintf(&bundle, "exported_at: %s\n", now().Format(time.RFC3339))
	fmt.Fprintf(&bundle, "redact_level: %s\n\n", redactor.level)
	bundle.WriteString("--- summary ---\n")
	bundle.WriteString(strings.TrimSpace(opts.Summary))
	bundle.WriteString("\n\n")
	for _, file := range files {
		fmt.Fprintf(&bundle, "--- logs/%s ---\n", file.Name)
		bundle.Write(file.Content)
		if len(file.Content) > 0 && file.Content[len(file.Content)-1] != '\n' {
			bundle.WriteByte('\n')
		}
		bundle.WriteByte('\n')
	}
	supportText := redactor.Redact(bundle.String())

	if !opts.Yes {
		if err := confirmExport(opts, supportText); err != nil {
			return "", err
		}
	}

	outPath := opts.OutPath
	if outPath == "" {
		outPath = fmt.Sprintf("gsbwifi-alive-support-%s.zip", now().Format("20060102-150405"))
	}
	// The logs have their own entries: summary.txt keeps only the part above
	// them. It was still redacted together with them, and the preview shows both.
	summaryText, _, _ := strings.Cut(supportText, "\n--- logs/")
	if err := writeZip(outPath, summaryText, files, redactor); err != nil {
		return "", err
	}
	absolute, absErr := filepath.Abs(outPath)
	if absErr == nil {
		outPath = absolute
	}
	return outPath, nil
}

func confirmExport(opts ExportOptions, supportText string) error {
	stdout := opts.Stdout
	if stdout == nil {
		stdout = os.Stdout
	}
	stdin := opts.Stdin
	if stdin == nil {
		stdin = os.Stdin
	}

	sample := supportText
	if len(sample) > 4000 {
		sample = truncateUTF8(sample, 4000) + "\n... (önizleme kısaltıldı)"
	}
	fmt.Fprintf(stdout, "=== Destek paketi önizlemesi ===\n%s\n\n", sample)
	fmt.Fprint(stdout, "Anonimleştirilmiş paket oluşturulsun mu? [y/N]: ")

	scanner := bufio.NewScanner(stdin)
	if !scanner.Scan() {
		return ErrNotConfirmed
	}
	answer := strings.ToLower(strings.TrimSpace(scanner.Text()))
	switch answer {
	case "y", "yes", "e", "evet":
		return nil
	default:
		return ErrNotConfirmed
	}
}

func readLogFiles(dir string, maxBytes int64) ([]logFile, error) {
	if dir == "" {
		return nil, nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, fmt.Errorf("read log directory %s: %w", dir, err)
	}

	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if isLogFileName(entry.Name()) {
			names = append(names, entry.Name())
		}
	}
	// Oldest rotation first, active file last.
	sort.SliceStable(names, func(i, j int) bool {
		return logOrder(names[i]) < logOrder(names[j])
	})

	// Fill the byte budget newest-first so the active gsbwifi-alive.log is
	// never dropped when older rotations exceed maxBytes, then reverse back to
	// chronological order (oldest first, active file last).
	var files []logFile
	remaining := maxBytes
	for i := len(names) - 1; i >= 0 && remaining > 0; i-- {
		name := names[i]
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			continue
		}
		if int64(len(data)) > remaining {
			data = data[int64(len(data))-remaining:]
		}
		remaining -= int64(len(data))
		files = append(files, logFile{Name: name, Content: data})
	}
	slices.Reverse(files)
	return files, nil
}

func truncateUTF8(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	end := maxBytes
	for end > 0 && !utf8.RuneStart(s[end]) {
		end--
	}
	return s[:end]
}

func isLogFileName(name string) bool {
	if name == LogFileName {
		return true
	}
	suffix, ok := strings.CutPrefix(name, LogFileName+".")
	if !ok || suffix == "" {
		return false
	}
	for i := 0; i < len(suffix); i++ {
		if suffix[i] < '0' || suffix[i] > '9' {
			return false
		}
	}
	n, err := strconv.Atoi(suffix)
	return err == nil && n >= 1
}

func logOrder(name string) int {
	suffix := strings.TrimPrefix(name, LogFileName)
	if suffix == "" {
		return 0
	}
	number, err := strconv.Atoi(strings.TrimPrefix(suffix, "."))
	if err != nil {
		return 0
	}
	return -number
}
