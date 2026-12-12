package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"examsFinder/m/exams"
)

// writeICS saves the exams as one .ics file, and says which exams it had to
// leave out because their date or time could not be read.
func writeICS(found []exams.Exam, filename string) {
	data, added, skipped := exams.ICS(found)

	if len(skipped) > 0 {
		fmt.Printf("\nLeft out %d exam(s) whose date or time could not be read: %s. Check them in the official schedule.\n", len(skipped), strings.Join(skipped, ", "))
	}

	if added == 0 {
		fmt.Println("No matching exams found - nothing to write.")
		return
	}

	if err := os.WriteFile(filename, data, 0644); err != nil {
		log.Fatalf("Error saving collective ICS file: %v", err)
	}
	fmt.Printf("\n Success! %d exam(s) compiled into a single file: %s\n", added, filename)
}
