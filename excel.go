package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

// readExcel flattens every sheet into plain text, one line per row with
// cells separated by spaces - mirroring what the PDF text extraction yields.
func readExcel(path string) (string, error) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	var sb strings.Builder
	for _, sheet := range f.GetSheetList() {
		rows, err := f.GetRows(sheet)
		if err != nil {
			return "", fmt.Errorf("reading sheet %q: %w", sheet, err)
		}
		for r, row := range rows {
			for c := range row {
				row[c] = normalizeExcelDate(f, sheet, c+1, r+1, row[c])
			}
			sb.WriteString(strings.Join(row, " "))
			sb.WriteString("\n")
		}
	}
	return sb.String(), nil
}

// normalizeExcelDate rewrites date-formatted cells as YYYY-MM-DD, since Excel
// otherwise renders them in its display format (e.g. "12-14-26"), which the
// exam parser doesn't recognise. Non-date cells are returned unchanged.
func normalizeExcelDate(f *excelize.File, sheet string, col, row int, formatted string) string {
	cell, err := excelize.CoordinatesToCellName(col, row)
	if err != nil {
		return formatted
	}
	styleID, err := f.GetCellStyle(sheet, cell)
	if err != nil || styleID == 0 {
		return formatted
	}
	style, err := f.GetStyle(styleID)
	if err != nil || !isDateFormat(style) {
		return formatted
	}
	raw, err := f.GetCellValue(sheet, cell, excelize.Options{RawCellValue: true})
	if err != nil {
		return formatted
	}
	serial, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return formatted
	}
	t, err := excelize.ExcelDateToTime(serial, false)
	if err != nil {
		return formatted
	}
	return t.Format("2006-01-02")
}

func isDateFormat(style *excelize.Style) bool {
	if (style.NumFmt >= 14 && style.NumFmt <= 17) || style.NumFmt == 22 {
		return true
	}
	if style.CustomNumFmt != nil {
		fmtStr := strings.ToLower(*style.CustomNumFmt)
		return strings.Contains(fmtStr, "y") && strings.Contains(fmtStr, "d")
	}
	return false
}
