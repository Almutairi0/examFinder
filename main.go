package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"examsFinder/m/exams"
)

func main() {
	fileFlag := flag.String("file", "", "path to the exam schedule PDF or Excel file (.xlsx/.xlsm) (skips the interactive file picker)")
	coursesFlag := flag.String("courses", "", "comma-separated course codes, e.g. MATH101,CS211")
	formatFlag := flag.String("format", "text", "output format: text or ics")
	extraFlag := flag.String("extra", "", "JSON file of exams typed in by hand, for pages of the PDF that are a picture (e.g. web/extra-exams.json)")
	groupFlag := flag.String("group", "", `for courses with separate exams per group, keep only this group, e.g. "Male students" or "Female students and branches"`)
	flag.Parse()

	if *fileFlag != "" {
		runNonInteractive(*fileFlag, *coursesFlag, *formatFlag, *extraFlag, *groupFlag)
		return
	}

	runInteractive()
}

// runNonInteractive drives the flag-based flow:
//
//	examsFinder --file Exams.pdf --courses MATH101,CS211 --format ics
func runNonInteractive(schedulePath, coursesCSV, format, extraPath, group string) {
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

	found := findExams(rawText, targetCourses)
	if extraPath != "" {
		found = addExtra(found, extraPath, targetCourses, exams.All(rawText))
	}
	found = exams.ForGroup(found, group)

	switch strings.ToLower(format) {
	case "ics":
		writeICS(found, "my_exam_schedule.ics")
	default:
		printExamsToTerminal(found)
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

	found := findExams(rawText, targetCourses)

	if outputMode == 2 {
		writeICS(found, "my_exam_schedule.ics")
	} else {
		printExamsToTerminal(found)
	}
}

// findExams pulls the exams for targetCourses out of the schedule text and
// says which course codes it found.
func findExams(rawText string, targetCourses []string) []exams.Exam {
	found := exams.Extract(rawText, targetCourses)
	for _, e := range found {
		fmt.Printf("Found target course! %s\n", e.Code)
	}
	return found
}

// addExtra adds the exams for targetCourses from a JSON file of exams typed
// in by hand (see exams.ExtraFile), when they belong to the same exam period.
func addExtra(found []exams.Exam, extraPath string, targetCourses []string, schedule []exams.Exam) []exams.Exam {
	data, err := os.ReadFile(extraPath)
	if err != nil {
		log.Fatalf("Failed to read %v: %v", extraPath, err)
	}
	extra, err := exams.ParseExtra(data)
	if err != nil {
		log.Fatalf("Failed to read %v: %v", extraPath, err)
	}
	want := map[string]bool{}
	for _, c := range targetCourses {
		want[strings.ToUpper(c)] = true
	}
	var chosen []exams.Exam
	for _, e := range extra {
		if want[strings.ToUpper(e.Code)] {
			chosen = append(chosen, e)
		}
	}
	merged, added := exams.Merge(found, chosen, schedule)
	for _, e := range merged[len(merged)-added:] {
		fmt.Printf("Found target course! %s (from %s)\n", e.Code, extraPath)
	}
	return merged
}
