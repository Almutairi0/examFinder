package exams

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// ExtraFile is a list of exams typed in by hand, for rows the parser can't
// read from the PDF (see PicturePages).
type ExtraFile struct {
	Note  string `json:"note,omitempty"`
	Exams []Exam `json:"exams"`
}

// ParseExtra reads an ExtraFile from JSON.
func ParseExtra(data []byte) ([]Exam, error) {
	var f ExtraFile
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("reading extra exams: %w", err)
	}
	return f.Exams, nil
}

// mergeWindow is how far outside the schedule's own exam dates an extra exam
// may fall and still count as part of the same exam period.
const mergeWindow = 14 * 24 * time.Hour

// Merge adds to parsed the extra exams that belong to the same exam period as
// schedule (their date is within two weeks of schedule's first or last exam),
// so a list typed in for one term is never added to another term's schedule.
// schedule is every exam read from the PDF; parsed may be just the student's
// courses. An extra exam already in parsed (same code, date and start time)
// is not added twice. It returns the merged list and how many were added.
func Merge(parsed, extra, schedule []Exam) ([]Exam, int) {
	first, last, ok := dateRange(schedule)
	if !ok {
		return parsed, 0
	}

	have := map[string]bool{}
	key := func(e Exam) string {
		return strings.ToUpper(e.Code) + "|" + e.Date + "|" + timeRegex.FindString(e.Time)
	}
	for _, e := range parsed {
		have[key(e)] = true
	}

	merged := append([]Exam(nil), parsed...)
	added := 0
	for _, e := range extra {
		d, err := time.Parse("2006-01-02", e.Date)
		if err != nil || d.Before(first.Add(-mergeWindow)) || d.After(last.Add(mergeWindow)) || have[key(e)] {
			continue
		}
		have[key(e)] = true
		merged = append(merged, e)
		added++
	}
	return merged, added
}

func dateRange(exams []Exam) (first, last time.Time, ok bool) {
	for _, e := range exams {
		d, err := time.Parse("2006-01-02", e.Date)
		if err != nil {
			continue
		}
		if !ok || d.Before(first) {
			first = d
		}
		if !ok || d.After(last) {
			last = d
		}
		ok = true
	}
	return first, last, ok
}

// ForGroup keeps the exams for one group of students. Some courses hold the
// same exam at different times for different groups (for example male
// students, and female students and branch campuses); exams with no group are
// for everyone and always kept. An empty group keeps every exam.
func ForGroup(exams []Exam, group string) []Exam {
	if group == "" {
		return exams
	}
	var kept []Exam
	for _, e := range exams {
		if e.Group == "" || strings.EqualFold(e.Group, group) {
			kept = append(kept, e)
		}
	}
	return kept
}
