// Package exams reads a University of Hail final exam schedule and turns the
// exams for a set of courses into a calendar. It works on bytes and strings
// only, so the same code runs in the command-line tool and, compiled to
// WebAssembly, in the browser.
package exams

import (
	"regexp"
	"strings"
)

// Exam is one row of the exam schedule.
type Exam struct {
	Code  string `json:"code"`
	Title string `json:"title"`
	Date  string `json:"date"`
	Day   string `json:"day"`
	Time  string `json:"time"`
	Place string `json:"place"`
	// Group is set when an exam is only for some students, such as "Male
	// students"; empty means everyone.
	Group string `json:"group,omitempty"`
}

var (
	dateRegex       = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	timeRegex       = regexp.MustCompile(`\d{2}:\d{2}`)
	spacedDashRegex = regexp.MustCompile(`(\d)\s+-\s+(\d)`)
	spacedTimeRegex = regexp.MustCompile(`(\d{1,2})\s*:\s*(\d{2})`)
	oddDateRegex    = regexp.MustCompile(`\b(\d{4})\s*[-·•–]\s*(\d{2})\s*[-·•–]\s*(\d{2})\b`)
	courseCodeRegex = regexp.MustCompile(`\b[A-Z]{2,4}\d{3,4}\b`)
	daysOfWeek      = map[string]bool{
		"SUNDAY": true, "MONDAY": true, "TUESDAY": true,
		"WEDNESDAY": true, "THURSDAY": true, "FRIDAY": true, "SATURDAY": true,
	}
)

// normalize rejoins the pieces that some PDF exports split apart, so the
// scanner sees "2026-12-24" and "09:00" as single words.
func normalize(rawText string) string {
	// Some PDFs split "2026-12-24" / "01:00-03:00" into "2026 - 12 - 24"; rejoin them.
	rawText = spacedDashRegex.ReplaceAllString(rawText, "$1-$2")
	// Some PDFs also put a space around the colon of a time ("09 :00", "03: 00"); rejoin
	// it so the time regex sees "09:00" instead of a stray "09" and ":00".
	rawText = spacedTimeRegex.ReplaceAllString(rawText, "$1:$2")
	// A few dates use a dot or en dash instead of a dash ("2026-06·09"); turn
	// any such separator in a yyyy-mm-dd shaped date back into a dash.
	rawText = oddDateRegex.ReplaceAllString(rawText, "$1-$2-$3")
	return rawText
}

// CourseCodes returns every course code in the schedule text (two to four
// capital letters, then three or four digits, like CSCE490 or ENG0013), once
// each, in the order they first appear.
func CourseCodes(rawText string) []string {
	seen := map[string]bool{}
	var codes []string
	for _, code := range courseCodeRegex.FindAllString(rawText, -1) {
		if !seen[code] {
			seen[code] = true
			codes = append(codes, code)
		}
	}
	return codes
}

// All returns every exam in the schedule text.
func All(rawText string) []Exam {
	return Extract(rawText, CourseCodes(rawText))
}

// Extract scans the raw schedule text word by word. For every occurrence of
// one of targetCourses, it pulls the exam block up to the next "College" or
// "Online" location marker and classifies each word inside it (date, day,
// time, AM/PM, or title).
func Extract(rawText string, targetCourses []string) []Exam {
	targets := map[string]bool{}
	for _, t := range targetCourses {
		targets[strings.ToUpper(strings.TrimSpace(t))] = true
	}

	words := strings.Fields(normalize(rawText))
	var exams []Exam

	for i := 0; i < len(words); i++ {
		if !targets[strings.ToUpper(words[i])] {
			continue
		}

		for j := i + 1; j < len(words); j++ {
			if words[j] != "College" && words[j] != "Online" {
				continue
			}

			var titleParts []string
			var examDate, examDay, examTime, amPm string

			for _, w := range words[i+1 : j] {
				cleanWord := strings.Trim(w, "| ")
				if cleanWord == "" {
					continue
				}
				if dateRegex.MatchString(cleanWord) {
					examDate = cleanWord
					continue
				}
				if daysOfWeek[strings.ToUpper(cleanWord)] {
					examDay = cleanWord
					continue
				}
				if strings.ToUpper(cleanWord) == "AM" || strings.ToUpper(cleanWord) == "PM" {
					amPm = cleanWord
					continue
				}
				if timeRegex.MatchString(cleanWord) {
					if examTime == "" {
						examTime = cleanWord
					} else {
						examTime = examTime + "-" + cleanWord
					}
					continue
				}
				if cleanWord != "At" {
					titleParts = append(titleParts, cleanWord)
				}
			}

			if amPm != "" && examTime != "" {
				examTime = examTime + " " + amPm
			}

			currentExam := Exam{
				Code:  words[i],
				Title: strings.Join(titleParts, " "),
				Date:  examDate,
				Day:   examDay,
				Time:  examTime,
				Place: words[j],
			}
			if words[j-1] == "At" {
				currentExam.Place = "At " + words[j]
			}

			exams = append(exams, currentExam)
			i = j
			break
		}
	}

	return exams
}
