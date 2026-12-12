# examsFinder

A fast, terminal-based CLI written in Go that scrapes, filters, and extracts specific exam schedules from a raw university exam-schedule PDF — then either prints them straight to your terminal or exports them as a `.ics` calendar file, complete with a 2-hour-before reminder alarm.

There is also a **website** version: the same Go parser compiled to WebAssembly, so students can pick their courses and download their `.ics` in the browser. See [Website](#website).

## Features

- Parses university exam-schedule PDFs **and Excel workbooks (`.xlsx` / `.xlsm`)** directly — no manual copy-pasting
- Filter down to just the courses you care about
- Two output modes:
  - **Terminal** — color-coded, at-a-glance view with a live "days left" countdown
  - **ICS** — a single `.ics` file with all matched exams, ready to import into Google Calendar, Apple Calendar, Outlook, etc., each with a built-in 2-hour reminder
- Works two ways:
  - **Flags**, for scripting or a one-liner
  - **Interactive prompts**, if you'd rather be walked through it

## Requirements

- Go 1.22+

## Installation

```bash
git clone https://github.com/Almutairi0/examFinder.git
cd examFinder
go build -o examsFinder .
```

## Usage

### Non-interactive (flags)

```bash
examsFinder --file assets/exams252.pdf --courses MATH101,CS211 --format ics
```

| Flag        | Required | Description                                                        |
|-------------|----------|----------------------------------------------------------------------|
| `--file`    | Yes      | Path to the exam schedule (`.pdf`, `.xlsx` or `.xlsm`)            |
| `--courses` | Yes      | Comma-separated course codes to match, e.g. `MATH101,CS211`         |
| `--format`  | No       | `text` (default) for terminal output, or `ics` to export a calendar file |
| `--extra`   | No       | JSON file of exams typed in by hand for pages of the PDF that are a picture, e.g. `web/extra-exams.json` |
| `--group`   | No       | For courses with a separate exam per group, keep only that group, e.g. `"Male students"` |

This produces `my_exam_schedule.ics` in the current directory when `--format ics` is used.

### Interactive

Just run it with no flags:

```bash
examsFinder
```

It will:
1. Auto-detect PDF / Excel file(s) in the current folder (or let you pick, if there's more than one)
2. Ask which course codes to look for
3. Ask whether you want terminal output or an `.ics` file

## Example

```bash
$ examsFinder --file Exams.pdf --courses MATH101 --format text

------
Code:   MATH101
Title:  Calculus I
Date:   2026-08-14 (FRIDAY) [30 days left]
Time:   09:00-11:00 AM
Place:  College of Science
```

## How it works

The PDF (or every sheet of the Excel workbook, row by row, with date cells normalized to `YYYY-MM-DD`) is parsed to plain text, then scanned token-by-token: whenever a target course code is found, everything up to the next location marker (`College` / `Online`) is classified as a date, weekday, time, AM/PM marker, or exam title — no fixed column offsets, so it's resilient to minor formatting differences across PDF exports.

## Pages that are a picture

In the College of Computer Science and Engineering schedules, page 1 (the general preparation courses: AINT115, EDUC115, EDUC125, CRCL115, IC111, ENGL100, ARB100) is a picture pasted into the PDF, not text, so no PDF reader can pick those exams up. examsFinder spots such pages and says so. For the current term they are typed in by hand in [`web/extra-exams.json`](web/extra-exams.json): the website adds them automatically, and the CLI adds them with `--extra web/extra-exams.json`. Exams in that file are only added to a schedule whose own exam dates are within two weeks of them, so last term's PDF never gets this term's list. Some of these courses have one exam time for male students and another for female students and branch campuses; the website asks which group the student is in, and the CLI takes `--group`.

When a new schedule comes out, type its picture page into `web/extra-exams.json` (same fields as the examples there).

## Project layout

| Path | What it does |
|------|--------------|
| `exams/` | The parser as a package that works on bytes: reads PDF text, finds course codes and exams, builds the `.ics`. Shared by the CLI and the website |
| `main.go` | Flag parsing and the two run modes (flags and interactive prompts) |
| `schedule.go` | Picks a reader by file extension and reads PDF text |
| `excel.go` | Flattens Excel sheets to text and normalizes date cells (CLI only) |
| `output.go` | Writes the `.ics` file for the CLI |
| `terminal.go` | Color-coded terminal output with the days-left countdown |
| `find.go` | Finds schedule files in the current folder |
| `cmd/wasm/` | WebAssembly entry point for the website |
| `web/` | The website: `index.html`, `app.js`, `style.css`, `_headers`, `build.sh` and `extra-exams.json` |
| `wrangler.jsonc` | Cloudflare Worker config that serves `web/dist` |

## Website

The site runs entirely in the browser. `cmd/wasm` compiles the `exams` package to WebAssembly and gives the page two functions, `examsFinder.parse(bytes)` and `examsFinder.ics(codes)`. The page is in Arabic, right to left. It ships the official schedule (`assets/exams261.pdf`, first term 2026/2027) and loads it by default, so students don't upload anything; they can still open "استخدام ملف PDF آخر" to read another PDF, which is read on their own device and never uploaded. Nothing is sent back to a server. The page lists every course in the schedule, the student ticks theirs, sees their exams with the days left, and downloads one `.ics` with a 2-hour reminder for each exam. Exam times are read as Riyadh time (UTC+3), whatever the student's own time zone.

It is hosted as a Cloudflare Worker that only serves static files (no Worker script), at `exams.almutairi0.dev`.

### Build

Needs Go and, to run or deploy, Node.js for `npx wrangler`.

```bash
./web/build.sh
```

This writes `web/dist/`: `examsfinder.wasm` (about 6.4 MB, 1.8 MB gzipped), `wasm_exec.js` copied from the same Go version, the page files and `_headers` (security headers). `web/dist/` is not committed.

### Run it locally

```bash
./web/build.sh
npx wrangler dev
```

Then open http://localhost:8787. The built-in schedule loads by itself; to try another, open "استخدام ملف PDF آخر" and choose, for example, `assets/exams252.pdf`.

### The built-in schedule

`web/build.sh` copies `assets/exams261.pdf` (first term 2026/2027) into the site as `schedule.pdf`, and the page loads it by default with the extra exams from `web/extra-exams.json` added. To build with another file, run `SCHEDULE=path/to/file.pdf ./web/build.sh`. If the file is missing, the page asks the student for a PDF instead.

### Deploy

```bash
./web/build.sh
npx wrangler login     # once
npx wrangler deploy
```

`wrangler.jsonc` attaches the Worker to `exams.almutairi0.dev` as a Custom Domain, so Cloudflare creates the DNS record and certificate itself (the name must not already have a CNAME record). It is a separate Worker (`examsfinder-web`), so the portfolio site is not touched. Requests to static assets are free.

To update the schedule for a new term: add the new PDF to `assets/`, point `SCHEDULE` in `web/build.sh` at it, change the term name in the `term` line of `web/index.html`, type any picture page into `web/extra-exams.json`, build and deploy again. Students then download a fresh `.ics`; tell them to delete the old exam events first so nothing is doubled.

## License

MIT
