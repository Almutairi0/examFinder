//go:build js && wasm

// Command wasm is the browser build of examsFinder. It runs the same parser
// as the command-line tool, so a student's PDF is read on their own device
// and never uploaded anywhere.
//
// It puts one object on the page, examsFinder, with two functions:
//
//	examsFinder.parse(bytes)  // bytes: a Uint8Array holding the schedule PDF
//	examsFinder.ics(codes)    // codes: an array of course codes from parse
//
// Both return a JSON string. parse returns {"exams": [...]} with every exam in
// the schedule, or {"error": "..."}. ics returns {"ics": "...", "added": n,
// "skipped": [...]} for the exams of the chosen courses from the last parse.
package main

import (
	"encoding/json"
	"fmt"
	"syscall/js"

	"examsFinder/m/exams"
)

// webExam is an exam as the page sees it: the schedule row, plus its start
// and end as RFC 3339 times when they could be read.
type webExam struct {
	exams.Exam
	Start string `json:"start,omitempty"`
	End   string `json:"end,omitempty"`
}

// lastParsed holds the exams from the most recent parse, so ics only needs
// the course codes the student ticked.
var lastParsed []exams.Exam

func main() {
	js.Global().Set("examsFinder", js.ValueOf(map[string]any{
		"parse": js.FuncOf(parse),
		"ics":   js.FuncOf(buildICS),
	}))
	select {} // keep the functions alive
}

func parse(_ js.Value, args []js.Value) (result any) {
	defer func() {
		if r := recover(); r != nil {
			result = toJSON(map[string]string{"error": fmt.Sprintf("could not read this PDF (%v)", r)})
		}
	}()

	if len(args) < 1 || args[0].Type() != js.TypeObject {
		return toJSON(map[string]string{"error": "no file given"})
	}
	data := make([]byte, args[0].Get("length").Int())
	js.CopyBytesToGo(data, args[0])

	text, err := exams.ReadPDF(data)
	if err != nil {
		return toJSON(map[string]string{"error": "could not read this PDF: " + err.Error()})
	}

	lastParsed = exams.All(text)
	out := make([]webExam, 0, len(lastParsed))
	for _, e := range lastParsed {
		w := webExam{Exam: e}
		if start, end, err := exams.Times(e); err == nil {
			w.Start = start.Format("2006-01-02T15:04:05Z07:00")
			w.End = end.Format("2006-01-02T15:04:05Z07:00")
		}
		out = append(out, w)
	}
	return toJSON(map[string]any{"exams": out})
}

func buildICS(_ js.Value, args []js.Value) any {
	var codes []string
	if len(args) > 0 && args[0].Type() == js.TypeObject {
		for i := 0; i < args[0].Length(); i++ {
			codes = append(codes, args[0].Index(i).String())
		}
	}

	want := map[string]bool{}
	for _, c := range codes {
		want[c] = true
	}
	var chosen []exams.Exam
	for _, e := range lastParsed {
		if want[e.Code] {
			chosen = append(chosen, e)
		}
	}

	data, added, skipped := exams.ICS(chosen)
	if skipped == nil {
		skipped = []string{}
	}
	return toJSON(map[string]any{"ics": string(data), "added": added, "skipped": skipped})
}

func toJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return `{"error":"internal error"}`
	}
	return string(b)
}
