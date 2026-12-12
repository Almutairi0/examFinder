package exams

import (
	"os"
	"regexp"
	"testing"
)

func TestExtractExamsSpacedDashes(t *testing.T) {
	raw := "SENG361 Engineering Software as a Service 2026 - 12 - 24 Thursday 01:00 - 03:00 PM At College"
	got := Extract(raw, []string{"SENG361"})
	if len(got) != 1 {
		t.Fatalf("want 1 exam, got %d", len(got))
	}
	e := got[0]
	if e.Date != "2026-12-24" || e.Time != "01:00-03:00 PM" || e.Title != "Engineering Software as a Service" {
		t.Fatalf("bad parse: %+v", e)
	}
}

func TestExtractExamsSpaceBeforeColon(t *testing.T) {
	raw := "CSCE364 Computer Graphics 2026-06-18 Thursday 09 :00 -11:00 AM At College"
	got := Extract(raw, []string{"CSCE364"})
	if len(got) != 1 {
		t.Fatalf("want 1 exam, got %d", len(got))
	}
	e := got[0]
	if e.Title != "Computer Graphics" {
		t.Fatalf("time leaked into title: %+v", e)
	}
	start, _, err := parseExamTimes(e.Date, e.Time)
	if err != nil {
		t.Fatalf("parseExamTimes(%q): %v", e.Time, err)
	}
	if start.Hour() != 9 || start.Minute() != 0 {
		t.Fatalf("start = %s, want 09:00 (examTime %q)", start.Format("15:04"), e.Time)
	}
}

func TestExtractExamsDotInDate(t *testing.T) {
	raw := "CSCE102 Computer Programming II 2026-06·09 Tuesday 09:00 -11:00 AM At College"
	got := Extract(raw, []string{"CSCE102"})
	if len(got) != 1 {
		t.Fatalf("want 1 exam, got %d", len(got))
	}
	e := got[0]
	if e.Date != "2026-06-09" || e.Title != "Computer Programming II" {
		t.Fatalf("bad parse: %+v", e)
	}
}

// TestSamplePDFTimes reads every exam in the bundled sample schedule and
// checks that each has a readable date and time and that no stray time
// digits end up in a course title.
func TestSamplePDFTimes(t *testing.T) {
	data, err := os.ReadFile("../assets/exams252.pdf")
	if err != nil {
		t.Fatalf("read sample PDF: %v", err)
	}
	raw, err := ReadPDF(data)
	if err != nil {
		t.Fatalf("parse sample PDF: %v", err)
	}
	exams := All(raw)
	if len(exams) < 100 {
		t.Fatalf("want 100+ exams from the sample PDF, got %d", len(exams))
	}
	stray := regexp.MustCompile(`\d{1,2}\s*:\s*\d{2}`)
	for _, e := range exams {
		if _, _, err := Times(e); err != nil {
			t.Errorf("%s: unreadable date or time: %v", e.Code, err)
		}
		if stray.MatchString(e.Title) {
			t.Errorf("%s: time in title %q (Time %q)", e.Code, e.Title, e.Time)
		}
		if e.Title == "" || e.Day == "" {
			t.Errorf("%s: missing title or day: %+v", e.Code, e)
		}
	}
}

func TestCourseCodesOncePerCodeInOrder(t *testing.T) {
	raw := "Course Code MGT212 Legal 2026-12-20 Sunday At College ENG0013 Eng 2026-12-21 Monday At College MGT212 again"
	got := CourseCodes(raw)
	want := []string{"MGT212", "ENG0013"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("CourseCodes = %v, want %v", got, want)
	}
}

func TestExtractIgnoresCaseAndSpaces(t *testing.T) {
	raw := "SENG361 Engineering Software as a Service 2026-12-24 Thursday 01:00-03:00 PM Online"
	got := Extract(raw, []string{" seng361 "})
	if len(got) != 1 || got[0].Place != "Online" {
		t.Fatalf("got %+v", got)
	}
}
