package exams

import (
	"fmt"
	"strings"
	"time"

	ics "github.com/arran4/golang-ical"
)

// BuildCalendar turns exams into calendar events, each with a reminder two
// hours before. An exam whose date or time can't be read is left out (and its
// course code returned in skipped) rather than given a made-up time.
func BuildCalendar(exams []Exam) (cal *ics.Calendar, added int, skipped []string) {
	cal = ics.NewCalendar()
	cal.SetMethod(ics.MethodPublish)
	cal.SetProductId("-//examsFinder//EN")
	seen := map[string]int{}
	made := time.Now()

	for _, e := range exams {
		startTime, endTime, err := Times(e)
		if err != nil {
			skipped = append(skipped, e.Code)
			continue
		}

		event := cal.AddEvent(eventUID(e.Code, seen))
		event.SetDtStampTime(made)
		event.SetSummary(summary(e))
		description := "Final Exam"
		if e.Group != "" {
			description += " (" + e.Group + ")"
		}
		event.SetDescription(description)
		event.SetLocation(e.Place)
		event.SetStartAt(startTime)
		event.SetEndAt(endTime)

		reminder := ics.NewAlarm("")
		reminder.SetSummary(fmt.Sprintf("%v coming in 2 hours", summary(e)))
		reminder.SetDescription(fmt.Sprintf("%v coming in 2 hours", summary(e)))
		reminder.SetAction(ics.ActionDisplay)
		reminder.SetTrigger("-PT2H")
		event.AddVAlarm(reminder)

		added++
	}

	return cal, added, skipped
}

// summary is the event title: the course code, then its title, so courses
// that share a title (or have none) can still be told apart.
func summary(e Exam) string {
	return strings.TrimSpace(strings.ToUpper(e.Code) + " " + e.Title)
}

// ICS returns the calendar for exams as the text of an .ics file, and the
// course codes it had to leave out because their date or time can't be read.
func ICS(exams []Exam) (data []byte, added int, skipped []string) {
	cal, added, skipped := BuildCalendar(exams)
	return []byte(cal.Serialize(ics.WithNewLineWindows)), added, skipped
}

// eventUID gives each exam an ID built from its course code, so importing
// the same schedule again updates the events instead of adding copies. A code
// that appears more than once gets -2, -3, ... after it.
func eventUID(courseCode string, seen map[string]int) string {
	code := strings.ToUpper(courseCode)
	seen[code]++
	if n := seen[code]; n > 1 {
		code = fmt.Sprintf("%s-%d", code, n)
	}
	return code + "@examfinder.local"
}

// Location is the time zone the schedule's times are written in. The
// University of Hail is in Saudi Arabia (UTC+3, no daylight saving), so times
// must not depend on the time zone of the machine (or browser) running this.
var Location = loadExamLocation()

func loadExamLocation() *time.Location {
	loc, err := time.LoadLocation("Asia/Riyadh")
	if err != nil {
		// No time zone database here (as in the browser): Riyadh is a fixed UTC+3.
		return time.FixedZone("+03", 3*60*60)
	}
	return loc
}

// Times returns when an exam starts and ends, in Riyadh time. An exam with a
// start time but no end time is taken to last two hours.
func Times(e Exam) (time.Time, time.Time, error) {
	return parseExamTimes(e.Date, e.Time)
}

func parseExamTimes(dateStr, timeStr string) (time.Time, time.Time, error) {
	times := timeRegex.FindAllString(timeStr, -1)
	if len(times) == 0 || dateStr == "" {
		return time.Time{}, time.Time{}, fmt.Errorf("invalid date/time inputs (date: '%s', time: '%s')", dateStr, timeStr)
	}

	startHM := times[0]
	var endHM string
	if len(times) >= 2 {
		endHM = times[1]
	} else {
		endHM = startHM
	}

	amPM := "AM"
	if strings.Contains(strings.ToUpper(timeStr), "PM") {
		amPM = "PM"
	}

	startTemplate := fmt.Sprintf("%s %s %s", dateStr, startHM, amPM)
	endTemplate := fmt.Sprintf("%s %s %s", dateStr, endHM, amPM)

	layout := "2006-01-02 03:04 PM"

	startTime, err := time.ParseInLocation(layout, startTemplate, Location)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	endTime, err := time.ParseInLocation(layout, endTemplate, Location)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	if len(times) < 2 {
		endTime = startTime.Add(2 * time.Hour)
	}

	return startTime, endTime, nil
}
