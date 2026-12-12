package main

import (
	"regexp"
	"testing"
)

func TestExtractExamsSpacedDashes(t *testing.T) {
	raw := "SENG361 Engineering Software as a Service 2026 - 12 - 24 Thursday 01:00 - 03:00 PM At College"
	got := extractExams(raw, []string{"SENG361"})
	if len(got) != 1 {
		t.Fatalf("want 1 exam, got %d", len(got))
	}
	e := got[0]
	if e.examDate != "2026-12-24" || e.examTime != "01:00-03:00 PM" || e.courseTitle != "Engineering Software as a Service" {
		t.Fatalf("bad parse: %+v", e)
	}
}

func TestExtractExamsSpaceBeforeColon(t *testing.T) {
	raw := "CSCE364 Computer Graphics 2026-06-18 Thursday 09 :00 -11:00 AM At College"
	got := extractExams(raw, []string{"CSCE364"})
	if len(got) != 1 {
		t.Fatalf("want 1 exam, got %d", len(got))
	}
	e := got[0]
	if e.courseTitle != "Computer Graphics" {
		t.Fatalf("time leaked into title: %+v", e)
	}
	start, _, err := parseExamTimes(e.examDate, e.examTime)
	if err != nil {
		t.Fatalf("parseExamTimes(%q): %v", e.examTime, err)
	}
	if start.Hour() != 9 || start.Minute() != 0 {
		t.Fatalf("start = %s, want 09:00 (examTime %q)", start.Format("15:04"), e.examTime)
	}
}

func TestExtractExamsDotInDate(t *testing.T) {
	raw := "CSCE102 Computer Programming II 2026-06·09 Tuesday 09:00 -11:00 AM At College"
	got := extractExams(raw, []string{"CSCE102"})
	if len(got) != 1 {
		t.Fatalf("want 1 exam, got %d", len(got))
	}
	e := got[0]
	if e.examDate != "2026-06-09" || e.courseTitle != "Computer Programming II" {
		t.Fatalf("bad parse: %+v", e)
	}
}

// TestSamplePDFTimes reads every exam in the bundled sample schedule and
// checks that no stray time digits end up in a course title.
func TestSamplePDFTimes(t *testing.T) {
	raw, err := readSchedule("assets/exams252.pdf")
	if err != nil {
		t.Fatalf("read sample PDF: %v", err)
	}
	codes := regexp.MustCompile(`\b[A-Z]{2,4}\d{3,4}\b`).FindAllString(raw, -1)
	exams := extractExams(raw, codes)
	if len(exams) < 100 {
		t.Fatalf("want 100+ exams from the sample PDF, got %d", len(exams))
	}
	stray := regexp.MustCompile(`\d{1,2}\s*:\s*\d{2}`)
	for _, e := range exams {
		if _, _, err := parseExamTimes(e.examDate, e.examTime); err != nil {
			t.Errorf("%s: unreadable date or time: %v", e.courseCode, err)
		}
		if stray.MatchString(e.courseTitle) {
			t.Errorf("%s: time in title %q (examTime %q)", e.courseCode, e.courseTitle, e.examTime)
		}
	}
}
