package main

import (
	"fmt"
	"time"

	"github.com/fatih/color"
)

func printExamsToTerminal(exams []exam) {
	for _, currentExam := range exams {
		fmt.Println("\n------")
		color.Cyan("Code:   %s\n", currentExam.courseCode)
		color.Blue("Title:  %s\n", currentExam.courseTitle)

		examTimeObj, err := time.Parse("2006-01-02", currentExam.examDate)
		if err != nil {
			color.Green("Date:   %s (%s)\n", currentExam.examDate, currentExam.examDay)
		} else {
			now := time.Now()
			today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
			daysLeft := int(examTimeObj.Sub(today).Hours() / 24)
			color.Green("Date:   %s (%s) [%d days left]\n", currentExam.examDate, currentExam.examDay, daysLeft)
		}

		color.White("Time:   %s\n", currentExam.examTime)
		color.Yellow("Place:  %s\n", currentExam.examPlace)
	}
}
