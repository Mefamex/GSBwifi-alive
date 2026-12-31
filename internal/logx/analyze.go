package logx

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Analyze parses slog text records and produces diagnostic aggregates.
func Analyze(content string, recent int) Analysis {
	if recent <= 0 {
		recent = 20
	}
	report := Analysis{
		Levels:     map[string]int{},
		Components: map[string]int{},
		Phases:     map[string]int{},
		ErrorCodes: map[string]int{},
		Reasons:    map[string]int{},
		States:     map[string]int{},
		Messages:   map[string]int{},
	}
	var records []LogRecord
	private := reportRedactor()
	for _, rawLine := range strings.Split(content, "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(rawLine, "\r"))
		if line == "" {
			continue
		}
		report.Lines++
		attrs, ok := parseSlogLine(line)
		if !ok {
			report.Skipped++
			continue
		}
		report.Parsed++
		rec := recordFromAttrs(attrs, line)
		rec.Message = private.Redact(rec.Message)
		records = append(records, rec)
		if rec.Time != "" {
			if report.FirstTime == "" || timeLess(rec.Time, report.FirstTime) {
				report.FirstTime = rec.Time
			}
			if report.LastTime == "" || timeLess(report.LastTime, rec.Time) {
				report.LastTime = rec.Time
			}
		}
		inc(report.Levels, rec.Level)
		inc(report.Components, rec.Component)
		inc(report.Phases, rec.Phase)
		inc(report.ErrorCodes, rec.ErrorCode)
		inc(report.Reasons, rec.Reason)
		inc(report.States, rec.State)
		inc(report.Messages, rec.Message)
	}
	usable := withoutInterrupted(records)
	for _, rec := range usable {
		if isProblemRecord(rec) {
			report.RecentErrors = append(report.RecentErrors, rec)
		}
	}
	if len(report.RecentErrors) > recent {
		report.RecentErrors = report.RecentErrors[len(report.RecentErrors)-recent:]
	}
	for i := range report.RecentErrors {
		private.redactRecord(&report.RecentErrors[i])
	}
	report.Outages = outages(usable)
	report.Findings = findings(usable)
	report.Frequent = topFrequencies(report.ErrorCodes, report.Reasons, report.Phases, report.Components, report.Messages)
	report.Recommendations = recommendations(usable)
	return report
}

// AnalyzeFile reads one log file. If path points to LogFileName, rotated
// siblings LogFileName.1, .2, ... are included. maxBytes limits total input.
func AnalyzeFile(path string, maxBytes int64) (Analysis, error) {
	if maxBytes <= 0 {
		maxBytes = 10 * 1024 * 1024
	}
	if path == "" {
		return Analysis{}, errors.New("log file path is required")
	}

	var chunks []string
	base := filepath.Base(path)
	dir := filepath.Dir(path)
	if base == LogFileName {
		files, err := readLogFiles(dir, maxBytes)
		if err != nil {
			return Analysis{}, err
		}
		if len(files) == 0 {
			return Analysis{}, os.ErrNotExist
		}
		for _, file := range files {
			chunks = append(chunks, string(file.Content))
		}
	} else {
		data, err := os.ReadFile(path)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return Analysis{}, err
			}
			return Analysis{}, err
		}
		if int64(len(data)) > maxBytes {
			data = data[int64(len(data))-maxBytes:]
		}
		chunks = append(chunks, string(data))
	}
	combined := strings.Join(chunks, "\n")
	return Analyze(combined, 50), nil
}
