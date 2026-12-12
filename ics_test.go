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
