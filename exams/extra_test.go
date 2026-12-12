package exams

import (
	"os"
	"reflect"
	"testing"
)

func TestPicturePagesFindsThePastedTable(t *testing.T) {
	data, err := os.ReadFile("../assets/exams252.pdf")
	if err != nil {
		t.Fatal(err)
	}
	pages, err := PicturePages(data)
	if err != nil {
		t.Fatal(err)
	}
	// Page 1 of the sample is a scanned picture of the general preparation
	// courses' exam table; every other page is text.
	if !reflect.DeepEqual(pages, []int{1}) {
		t.Fatalf("PicturePages = %v, want [1]", pages)
	}
}

func TestExtraExamsFileIsReadable(t *testing.T) {
	data, err := os.ReadFile("../web/extra-exams.json")
	if err != nil {
		t.Fatal(err)
	}
	extra, err := ParseExtra(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(extra) == 0 {
		t.Fatal("no exams in web/extra-exams.json")
	}
	for _, e := range extra {
		if _, _, err := Times(e); err != nil {
			t.Errorf("%s: unreadable date or time: %v", e.Code, err)
		}
		if e.Code == "" || e.Day == "" || e.Place == "" {
			t.Errorf("missing field: %+v", e)
		}
	}
}

func TestMergeOnlyAddsExamsFromTheSamePeriod(t *testing.T) {
	schedule := []Exam{
		{Code: "MGT212", Date: "2026-12-20", Time: "09:00-11:00 AM"},
		{Code: "SENG365", Date: "2026-12-29", Time: "09:00-11:00 AM"},
	}
	extra := []Exam{
		{Code: "AINT115", Date: "2026-12-20", Time: "10:00-11:00 AM", Group: "Male students"},
		{Code: "AINT115", Date: "2026-12-20", Time: "12:00-01:00 PM", Group: "Female students and branches"},
		{Code: "MGT212", Date: "2026-12-20", Time: "09:00-11:00 AM"}, // already read from the PDF
		{Code: "ARB100", Date: "2026-06-10", Time: "10:00-11:00 AM"}, // another term
	}
	merged, added := Merge(schedule, extra, schedule)
	if added != 2 || len(merged) != 4 {
		t.Fatalf("added=%d len=%d, want 2 and 4: %+v", added, len(merged), merged)
	}

	// Only the student's own courses were parsed, but the period still comes
	// from the whole schedule.
	merged, added = Merge(nil, extra[:1], schedule)
	if added != 1 || len(merged) != 1 {
		t.Fatalf("added=%d len=%d, want 1 and 1", added, len(merged))
	}

	if _, added := Merge(nil, extra, nil); added != 0 {
		t.Fatalf("added %d with no schedule dates, want 0", added)
	}
}

func TestForGroupKeepsSharedExams(t *testing.T) {
	exams := []Exam{
		{Code: "AINT115", Group: "Male students"},
		{Code: "AINT115", Group: "Female students and branches"},
		{Code: "EDUC115"},
	}
	got := ForGroup(exams, "female students and branches")
	if len(got) != 2 || got[0].Group != "Female students and branches" || got[1].Code != "EDUC115" {
		t.Fatalf("ForGroup = %+v", got)
	}
	if len(ForGroup(exams, "")) != 3 {
		t.Fatal("empty group should keep every exam")
	}
}
