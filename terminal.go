package main

import (
	"fmt"
	"time"

	"examsFinder/m/exams"
	"github.com/fatih/color"
)

func printExamsToTerminal(found []exams.Exam) {
	for _, currentExam := range found {
		fmt.Println("\n------")
		color.Cyan("Code:   %s\n", currentExam.Code)
		color.Blue("Title:  %s\n", currentExam.Title)

		examTimeObj, err := time.Parse("2006-01-02", currentExam.Date)
		if err != nil {
			color.Green("Date:   %s (%s)\n", currentExam.Date, currentExam.Day)
		} else {
			now := time.Now()
			today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
			daysLeft := int(examTimeObj.Sub(today).Hours() / 24)
			color.Green("Date:   %s (%s) [%d days left]\n", currentExam.Date, currentExam.Day, daysLeft)
		}

		color.White("Time:   %s\n", currentExam.Time)
		color.Yellow("Place:  %s\n", currentExam.Place)
		if currentExam.Group != "" {
			color.Magenta("Group:  %s\n", currentExam.Group)
		}
	}
}
