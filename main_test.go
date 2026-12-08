package main

import "testing"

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
