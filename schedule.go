package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"examsFinder/m/exams"
)

// readSchedule dispatches on file extension so PDFs and Excel workbooks both
// end up as the same whitespace-separated text that extractExams scans.
func readSchedule(path string) (string, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".xlsx", ".xlsm":
		return readExcel(path)
	case ".pdf":
		return readPdf(path)
	default:
		return "", fmt.Errorf("unsupported file type %q (expected .pdf, .xlsx or .xlsm)", filepath.Ext(path))
	}
}

func readPdf(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	text, err := exams.ReadPDF(data)
	if err != nil {
		return "", err
	}
	if pages, err := exams.PicturePages(data); err == nil && len(pages) > 0 {
		fmt.Fprintf(os.Stderr, "Note: page(s) %v of %s are a picture, not text, so their exams can't be read. Add them with --extra (see web/extra-exams.json).\n", pages, filepath.Base(path))
	}
	return text, nil
}
