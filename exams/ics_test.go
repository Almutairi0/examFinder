package exams

import (
	"strings"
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
	exams := []Exam{
		{Code: "CSCE364", Title: "Computer Graphics", Date: "2026-06-18", Time: "09:00--11:00 AM", Place: "At College"},
		{Code: "CSCE102", Title: "Computer Programming II", Date: "", Time: "09:00--11:00 AM", Place: "At College"},
		{Code: "MATH101", Title: "Calculus I", Date: "2026-06-20", Time: "", Place: "At College"},
	}
	cal, added, skipped := BuildCalendar(exams)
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
	exams := []Exam{
		{Code: "CSCE364", Title: "Computer Graphics", Date: "2026-06-18", Time: "09:00--11:00 AM"},
		{Code: "SENG361", Title: "Software as a Service", Date: "2026-06-20", Time: "01:00-03:00 PM"},
		{Code: "seng361", Title: "Software as a Service", Date: "2026-06-21", Time: "01:00-03:00 PM"},
	}
	uids := func() []string {
		cal, _, _ := BuildCalendar(exams)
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

func TestICSHasOneEventPerReadableExam(t *testing.T) {
	data, added, skipped := ICS([]Exam{
		{Code: "CSCE364", Title: "Computer Graphics", Date: "2026-06-18", Time: "09:00-11:00 AM", Place: "At College"},
		{Code: "CSCE102", Title: "Computer Programming II", Date: "2026-06-19"},
	})
	text := string(data)
	if added != 1 || len(skipped) != 1 || strings.Count(text, "BEGIN:VEVENT") != 1 {
		t.Fatalf("added=%d skipped=%v events=%d", added, skipped, strings.Count(text, "BEGIN:VEVENT"))
	}
	for _, want := range []string{"UID:CSCE364@examfinder.local", "DTSTART:20260618T060000Z", "TRIGGER:-PT2H", "DTSTAMP:", "SUMMARY:CSCE364 Computer Graphics"} {
		if !strings.Contains(text, want) {
			t.Errorf("ICS is missing %q:\n%s", want, text)
		}
	}
}
