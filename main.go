package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type exam struct {
	courseCode  string
	courseTitle string
	examDate    string
	examDay     string
	examTime    string
	examPlace   string
}

func main() {
	fileFlag := flag.String("file", "", "path to the exam schedule PDF or Excel file (.xlsx/.xlsm) (skips the interactive file picker)")
	coursesFlag := flag.String("courses", "", "comma-separated course codes, e.g. MATH101,CS211")
	formatFlag := flag.String("format", "text", "output format: text or ics")
	flag.Parse()

	if *fileFlag != "" {
		runNonInteractive(*fileFlag, *coursesFlag, *formatFlag)
		return
	}

	runInteractive()
}

// runNonInteractive drives the flag-based flow:
//
//	examsFinder --file Exams.pdf --courses MATH101,CS211 --format ics
func runNonInteractive(schedulePath, coursesCSV, format string) {
	if coursesCSV == "" {
		log.Fatalf("--courses is required when --file is set (e.g. --courses MATH101,CS211)")
	}

	var targetCourses []string
	for _, c := range strings.Split(coursesCSV, ",") {
		c = strings.TrimSpace(c)
		if c != "" {
			targetCourses = append(targetCourses, c)
		}
	}

	rawText, err := readSchedule(schedulePath)
	if err != nil {
		log.Fatalf("Failed to read %v: %v", schedulePath, err)
	}

	exams := extractExams(rawText, targetCourses)

	switch strings.ToLower(format) {
	case "ics":
		writeICS(exams, "my_exam_schedule.ics")
	default:
		printExamsToTerminal(exams)
	}
}

// runInteractive keeps the original prompt-driven flow, for anyone who runs
// examsFinder with no flags at all.
func runInteractive() {
	targetFolder := "."
	pdfFiles := find(targetFolder, ".pdf", ".xlsx", ".xlsm")

	if len(pdfFiles) == 0 {
		log.Fatalf("There are no PDF or Excel files to read")
	}

	var selectedPDF string
	scanner := bufio.NewScanner(os.Stdin)

	if len(pdfFiles) > 1 {
		fmt.Println("There is more than one file choose one")
		for i, path := range pdfFiles {
			fmt.Printf("%v %v\n", i+1, path)
		}
		fmt.Println("\nEnter a Number")
		scanner.Scan()
		choiceStr := strings.TrimSpace(scanner.Text())
		choice, err := strconv.Atoi(choiceStr)
		if err != nil || choice < 1 || choice > len(pdfFiles) {
			log.Fatalf("Invalid selection")
		}
		selectedPDF = pdfFiles[choice-1]
	} else {
		selectedPDF = pdfFiles[0]
	}

	fmt.Printf("\nTargeting file: %s\n\n", selectedPDF)

	var targetCourses []string
	fmt.Println("Enter your course codes (press Enter on a blank line to stop):")
	for scanner.Scan() {
		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			break
		}
		targetCourses = append(targetCourses, input)
		fmt.Printf("Your courses: %v\n", targetCourses)
	}
	if err := scanner.Err(); err != nil {
		log.Printf("Error reading input standard error: %v", err)
	}

	var outputMode int
	fmt.Println("\nChoose 1 for terminal version and 2 for ics version")
	_, err := fmt.Scan(&outputMode)
	if err != nil {
		log.Fatalf("Invalid input, expected a number: %v", err)
	}

	rawText, err := readSchedule(selectedPDF)
	if err != nil {
		log.Fatalf("Failed to read %v: %v", selectedPDF, err)
	}

	exams := extractExams(rawText, targetCourses)

	if outputMode == 2 {
		writeICS(exams, "my_exam_schedule.ics")
	} else {
		printExamsToTerminal(exams)
	}
}
