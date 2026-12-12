package main

import (
	"fmt"
	"regexp"
	"strings"
)

// extractExams scans the raw PDF text word-by-word. For every occurrence of
// one of targetCourses, it pulls the exam block up to the next "College" or
// "Online" location marker and classifies each token inside it (date, day,
// time, AM/PM, or title) - same logic as the original main(), just pulled
// into its own function so both run modes can share it.
func extractExams(rawText string, targetCourses []string) []exam {
	dateRegex := regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	timeRegex := regexp.MustCompile(`\d{2}:\d{2}`)
	daysOfWeek := map[string]bool{
		"SUNDAY": true, "MONDAY": true, "TUESDAY": true,
		"WEDNESDAY": true, "THURSDAY": true, "FRIDAY": true, "SATURDAY": true,
	}

	// Some PDFs split "2026-12-24" / "01:00-03:00" into "2026 - 12 - 24"; rejoin them.
	rawText = regexp.MustCompile(`(\d)\s+-\s+(\d)`).ReplaceAllString(rawText, "$1-$2")
	// Some PDFs also put a space around the colon of a time ("09 :00", "03: 00"); rejoin
	// it so the time regex sees "09:00" instead of a stray "09" and ":00".
	rawText = regexp.MustCompile(`(\d{1,2})\s*:\s*(\d{2})`).ReplaceAllString(rawText, "$1:$2")
	// A few dates use a dot or en dash instead of a dash ("2026-06·09"); turn
	// any such separator in a yyyy-mm-dd shaped date back into a dash.
	rawText = regexp.MustCompile(`\b(\d{4})\s*[-·•–]\s*(\d{2})\s*[-·•–]\s*(\d{2})\b`).ReplaceAllString(rawText, "$1-$2-$3")
	words := strings.Fields(rawText)
	var exams []exam

	for i := 0; i < len(words); i++ {
		if !isTargetCourse(words[i], targetCourses) {
			continue
		}
		fmt.Printf("Found target course! %s\n", words[i])

		for j := i + 1; j < len(words); j++ {
			if words[j] != "College" && words[j] != "Online" {
				continue
			}

			blockWords := words[i+1 : j]
			var titleParts []string
			var examDate, examDay, examTime, amPm string

			for _, w := range blockWords {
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

			currentExam := exam{
				courseCode:  words[i],
				courseTitle: strings.Join(titleParts, " "),
				examDate:    examDate,
				examDay:     examDay,
				examTime:    examTime,
				examPlace:   words[j],
			}
			if j > 0 && words[j-1] == "At" {
				currentExam.examPlace = "At " + words[j]
			}

			exams = append(exams, currentExam)
			i = j
			break
		}
	}

	return exams
}

func isTargetCourse(word string, targets []string) bool {
	for _, target := range targets {
		if strings.EqualFold(word, target) {
			return true
		}
	}
	return false
}
