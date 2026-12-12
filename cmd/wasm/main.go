//go:build js && wasm

// Command wasm is the browser build of examsFinder. It runs the same parser
// as the command-line tool, so a student's PDF is read on their own device
// and never uploaded anywhere.
//
// It puts one object on the page, examsFinder, with two functions:
//
//	examsFinder.parse(bytes, extra)  // bytes: a Uint8Array holding the schedule PDF
//	                                 // extra: optional text of extra-exams.json
//	examsFinder.ics(codes, group)    // codes: course codes from parse; group: optional
//
// Both return a JSON string. parse returns {"exams": [...], "picturePages":
// [...], "extraAdded": n} with every exam in the schedule (plus the typed-in
// extra exams for the same exam period), or {"error": "..."}. ics returns
// {"ics": "...", "added": n, "skipped": [...]} for the exams of the chosen
// courses from the last parse, keeping only the given group's exams where a
// course has one per group.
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

	all := exams.All(text)
	lastParsed = all

	extraAdded := 0
	if len(args) > 1 && args[1].Type() == js.TypeString && args[1].String() != "" {
		extra, err := exams.ParseExtra([]byte(args[1].String()))
		if err != nil {
			return toJSON(map[string]string{"error": err.Error()})
		}
		lastParsed, extraAdded = exams.Merge(all, extra, all)
	}

	picturePages, _ := exams.PicturePages(data)
	if picturePages == nil {
		picturePages = []int{}
	}

	out := make([]webExam, 0, len(lastParsed))
	for _, e := range lastParsed {
		w := webExam{Exam: e}
		if start, end, err := exams.Times(e); err == nil {
			w.Start = start.Format("2006-01-02T15:04:05Z07:00")
			w.End = end.Format("2006-01-02T15:04:05Z07:00")
		}
		out = append(out, w)
	}
	return toJSON(map[string]any{"exams": out, "picturePages": picturePages, "extraAdded": extraAdded})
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
	group := ""
	if len(args) > 1 && args[1].Type() == js.TypeString {
		group = args[1].String()
	}

	var chosen []exams.Exam
	for _, e := range exams.ForGroup(lastParsed, group) {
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
