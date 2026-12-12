package main

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/ledongthuc/pdf"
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
	f, r, err := pdf.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	var buf bytes.Buffer
	b, err := r.GetPlainText()
	if err != nil {
		return "", err
	}

	_, err = buf.ReadFrom(b)
	if err != nil {
		return "", err
	}

	return buf.String(), nil
}
