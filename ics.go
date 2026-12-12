package main

import (
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"
	"time"

	ics "github.com/arran4/golang-ical"
)

func writeICS(exams []exam, filename string) {
	cal := ics.NewCalendar()
	cal.SetMethod(ics.MethodPublish)
	hasCalEvents := false

	for _, currentExam := range exams {
		event := cal.AddEvent(fmt.Sprintf("%d-%s@examfinder.local", time.Now().UnixNano(), currentExam.courseCode))
		event.SetSummary(currentExam.courseTitle)
		event.SetDescription("Final Exam")
		event.SetLocation(currentExam.examPlace)

		startTime, endTime, err := parseExamTimes(currentExam.examDate, currentExam.examTime)
		if err != nil {
			log.Printf("Error parsing exam time for %s: %v. Using fallback times.", currentExam.courseCode, err)
			startTime = time.Now()
			endTime = time.Now().Add(2 * time.Hour)
		}
		event.SetStartAt(startTime)
		event.SetEndAt(endTime)

		reminder := ics.NewAlarm("")
		reminder.SetSummary(fmt.Sprintf("%v coming in 2 hours", currentExam.courseTitle))
		reminder.SetDescription(fmt.Sprintf("%v coming in 2 hours", currentExam.courseTitle))
		reminder.SetAction(ics.ActionDisplay)
		reminder.SetTrigger("-PT2H")
		event.AddVAlarm(reminder)

		hasCalEvents = true
		fmt.Printf("Added %s to calendar stream.\n", currentExam.courseCode)
	}

	if !hasCalEvents {
		fmt.Println("No matching exams found - nothing to write.")
		return
	}

	err := os.WriteFile(filename, []byte(cal.Serialize(ics.WithNewLineWindows)), 0644)
	if err != nil {
		log.Fatalf("Error saving collective ICS file: %v", err)
	}
	fmt.Printf("\n Success! All exams compiled into a single file: %s\n", filename)
}

// examLocation is the time zone the schedule's times are written in. The
// University of Hail is in Saudi Arabia (UTC+3, no daylight saving), so times
// must not depend on the time zone of the machine running examsFinder.
var examLocation = loadExamLocation()

func loadExamLocation() *time.Location {
	loc, err := time.LoadLocation("Asia/Riyadh")
	if err != nil {
		// No time zone database on this system: Riyadh is a fixed UTC+3.
		return time.FixedZone("+03", 3*60*60)
	}
	return loc
}

func parseExamTimes(dateStr, timeStr string) (time.Time, time.Time, error) {
	timeRegex := regexp.MustCompile(`\d{2}:\d{2}`)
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

	startTime, err := time.ParseInLocation(layout, startTemplate, examLocation)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	endTime, err := time.ParseInLocation(layout, endTemplate, examLocation)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	if len(times) < 2 {
		endTime = startTime.Add(2 * time.Hour)
	}

	return startTime, endTime, nil
}
