package main

import (
	"testing"
	"time"
)

func TestParseExamTimesUsesRiyadhTime(t *testing.T) {
	start, end, err := parseExamTimes("2026-06-18", "09:00--11:00 AM")
	if err != nil {
		t.Fatal(err)
	}
	// 09:00 in Riyadh (UTC+3) is 06:00 UTC, whatever the machine's time zone.
	wantStart := time.Date(2026, 6, 18, 6, 0, 0, 0, time.UTC)
	wantEnd := time.Date(2026, 6, 18, 8, 0, 0, 0, time.UTC)
	if !start.Equal(wantStart) || !end.Equal(wantEnd) {
		t.Fatalf("got %s to %s, want %s to %s", start.UTC(), end.UTC(), wantStart, wantEnd)
	}
}

func TestBuildCalendarSkipsUnreadableTimes(t *testing.T) {
	exams := []exam{
		{courseCode: "CSCE364", courseTitle: "Computer Graphics", examDate: "2026-06-18", examTime: "09:00--11:00 AM", examPlace: "At College"},
		{courseCode: "CSCE102", courseTitle: "Computer Programming II", examDate: "", examTime: "09:00--11:00 AM", examPlace: "At College"},
		{courseCode: "MATH101", courseTitle: "Calculus I", examDate: "2026-06-20", examTime: "", examPlace: "At College"},
	}
	cal, added, skipped := buildCalendar(exams)
	if added != 1 || len(cal.Events()) != 1 {
		t.Fatalf("want 1 event, got added=%d events=%d", added, len(cal.Events()))
	}
	if len(skipped) != 2 || skipped[0] != "CSCE102" || skipped[1] != "MATH101" {
		t.Fatalf("skipped = %v, want [CSCE102 MATH101]", skipped)
	}
	start, err := cal.Events()[0].GetStartAt()
	if err != nil {
		t.Fatal(err)
	}
	if want := time.Date(2026, 6, 18, 6, 0, 0, 0, time.UTC); !start.Equal(want) {
		t.Fatalf("start = %s, want %s", start, want)
	}
}

func TestBuildCalendarStableUIDs(t *testing.T) {
	exams := []exam{
		{courseCode: "CSCE364", courseTitle: "Computer Graphics", examDate: "2026-06-18", examTime: "09:00--11:00 AM"},
		{courseCode: "SENG361", courseTitle: "Software as a Service", examDate: "2026-06-20", examTime: "01:00-03:00 PM"},
		{courseCode: "seng361", courseTitle: "Software as a Service", examDate: "2026-06-21", examTime: "01:00-03:00 PM"},
	}
	uids := func() []string {
		cal, _, _ := buildCalendar(exams)
		var ids []string
		for _, e := range cal.Events() {
			ids = append(ids, e.Id())
		}
		return ids
	}
	first, second := uids(), uids()
	want := []string{"CSCE364@examfinder.local", "SENG361@examfinder.local", "SENG361-2@examfinder.local"}
	for i := range want {
		if first[i] != want[i] || second[i] != want[i] {
			t.Fatalf("UIDs = %v then %v, want %v both times", first, second, want)
		}
	}
}
