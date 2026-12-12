// examsFinder web page. The PDF is parsed by the Go code compiled to
// WebAssembly (cmd/wasm), right here in the browser.
"use strict";

(() => {
  const $ = (id) => document.getElementById(id);
  const TZ = "Asia/Riyadh";
  const STORE_KEY = "examsFinder.courses";
  const GROUP_KEY = "examsFinder.group";

  const el = {
    file: $("file"), drop: $("drop"), status: $("status"), official: $("official"),
    stepCourses: $("step-courses"), search: $("search"), clear: $("clear"),
    count: $("count"), courses: $("courses"),
    stepExams: $("step-exams"), empty: $("empty"), exams: $("exams"),
    actions: $("actions"), download: $("download"), skipped: $("skipped"),
    pictures: $("pictures"), groupBox: $("group-box"), groups: $("groups"),
  };

  let allExams = [];                       // every exam in the schedule
  let chosen = new Set(loadChosen());      // course codes the student ticked
  let group = loadGroup();                 // "" = show every group's exam
  let extraText = "";                      // extra-exams.json, if the site has one

  // ---------- WebAssembly ----------

  async function startReader() {
    const go = new Go();
    const url = "examsfinder.wasm";
    let result;
    try {
      result = await WebAssembly.instantiateStreaming(fetch(url), go.importObject);
    } catch (_) {
      // Some servers send the wrong content type; fall back to a plain fetch.
      const bytes = await (await fetch(url)).arrayBuffer();
      result = await WebAssembly.instantiate(bytes, go.importObject);
    }
    go.run(result.instance);
  }

  // ---------- Reading a schedule ----------

  function readSchedule(bytes, label) {
    setStatus(`Reading ${label}…`);
    // Let the status paint before the (synchronous) parse runs.
    return new Promise((resolve) => setTimeout(() => {
      const res = JSON.parse(globalThis.examsFinder.parse(new Uint8Array(bytes), extraText));
      if (res.error) {
        setStatus(`That file didn't work: ${res.error}. Check that it is the exam schedule PDF.`, true);
        return resolve(false);
      }
      if (!res.exams || res.exams.length === 0) {
        setStatus("No exams were found in that PDF. Check that it is the final exam schedule.", true);
        return resolve(false);
      }
      allExams = res.exams;
      const codes = new Set(allExams.map((e) => e.code));
      setStatus(`Found ${allExams.length} exams for ${codes.size} courses in ${label}.`);
      showPictureNote(res.picturePages || [], res.extraAdded || 0);
      renderCourses();
      renderExams();
      el.stepCourses.hidden = false;
      el.stepExams.hidden = false;
      resolve(true);
    }, 30));
  }

  // Some pages of the PDF are a pasted picture of a table, which can't be read
  // as text. The site can fill those in from extra-exams.json.
  function showPictureNote(pages, extraAdded) {
    el.pictures.hidden = pages.length === 0;
    if (pages.length === 0) return;
    const which = pages.length === 1 ? `Page ${pages[0]} of this PDF is` : `Pages ${pages.join(", ")} of this PDF are`;
    if (extraAdded > 0) {
      el.pictures.className = "note";
      el.pictures.textContent = `${which} a picture, not text. Its ${extraAdded} exams (the general preparation courses) were added from a list typed in from the official schedule.`;
    } else {
      el.pictures.className = "warn";
      el.pictures.textContent = `${which} a picture, not text, so its exams can't be read here. Check that page in the PDF.`;
    }
  }

  async function loadExtra() {
    try {
      const resp = await fetch("extra-exams.json", { cache: "no-cache" });
      if (resp.ok) extraText = await resp.text();
    } catch (_) { /* no extra exams */ }
  }

  async function readFile(file) {
    if (!file) return;
    if (!/\.pdf$/i.test(file.name) && file.type !== "application/pdf") {
      setStatus("Please choose the schedule as a PDF file.", true);
      return;
    }
    readSchedule(await file.arrayBuffer(), file.name);
  }

  // The site can ship the official schedule as schedule.pdf. If it's there,
  // load it straight away; if not (404), the student drops in their own.
  async function loadOfficial() {
    try {
      const resp = await fetch("schedule.pdf", { cache: "no-cache" });
      if (!resp.ok) return false;
      const bytes = await resp.arrayBuffer();
      const ok = await readSchedule(bytes, "the official schedule");
      el.official.hidden = !ok;
      return ok;
    } catch (_) {
      return false;
    }
  }

  // ---------- Courses ----------

  function courseList() {
    // One entry per course code, with the first title seen for it.
    const byCode = new Map();
    for (const e of allExams) if (!byCode.has(e.code)) byCode.set(e.code, e.title);
    return [...byCode].sort((a, b) => a[0].localeCompare(b[0]));
  }

  function renderCourses() {
    el.courses.replaceChildren();
    for (const [code, title] of courseList()) {
      const li = document.createElement("li");
      li.dataset.search = `${code} ${title}`.toLowerCase();
      const label = document.createElement("label");
      const box = document.createElement("input");
      box.type = "checkbox";
      box.value = code;
      box.checked = chosen.has(code);
      box.addEventListener("change", () => {
        if (box.checked) chosen.add(code); else chosen.delete(code);
        saveChosen();
        renderExams();
      });
      const c = document.createElement("span");
      c.className = "code";
      c.textContent = code;
      const t = document.createElement("span");
      t.className = "title";
      t.textContent = title;
      label.append(box, c, t);
      li.append(label);
      el.courses.append(li);
    }
    filterCourses();
  }

  function filterCourses() {
    const q = el.search.value.trim().toLowerCase();
    let shown = 0;
    for (const li of el.courses.children) {
      const match = !q || li.dataset.search.includes(q);
      li.hidden = !match;
      if (match) shown++;
    }
    const total = el.courses.children.length;
    el.count.textContent = q ? `${shown} of ${total} courses match` : `${total} courses`;
  }

  // ---------- Exams ----------

  function selectedExams() {
    return allExams
      .filter((e) => chosen.has(e.code))
      .filter((e) => !group || !e.group || e.group === group)
      .sort((a, b) => (a.start || a.date || "~").localeCompare(b.start || b.date || "~"));
  }

  // Some courses hold their exam at different times for different groups of
  // students. When a ticked course does, ask which group the student is in.
  function renderGroups() {
    const groups = [...new Set(allExams.filter((e) => chosen.has(e.code) && e.group).map((e) => e.group))];
    el.groupBox.hidden = groups.length === 0;
    if (groups.length === 0) return;
    el.groups.replaceChildren();
    for (const [value, text] of [...groups.map((g) => [g, g]), ["", "Show both"]]) {
      const label = document.createElement("label");
      const radio = document.createElement("input");
      radio.type = "radio";
      radio.name = "group";
      radio.value = value;
      radio.checked = value === group;
      radio.addEventListener("change", () => { group = value; saveGroup(); renderExams(); });
      label.append(radio, ` ${text}`);
      el.groups.append(label);
    }
  }

  function renderExams() {
    renderGroups();
    const list = selectedExams();
    el.exams.replaceChildren();
    el.empty.hidden = list.length > 0;
    el.actions.hidden = list.length === 0;
    el.skipped.hidden = true;

    for (const e of list) {
      const li = document.createElement("li");
      li.className = "exam";

      const head = document.createElement("div");
      head.className = "exam-head";
      const code = document.createElement("span");
      code.className = "code";
      code.textContent = e.code;
      const title = document.createElement("span");
      title.className = "title";
      title.textContent = e.title;
      const left = document.createElement("span");
      left.className = "left";
      const days = daysLeft(e.date);
      left.textContent = daysLabel(days);
      if (days !== null && days < 0) li.classList.add("past");
      if (days !== null && days >= 0 && days <= 3) left.classList.add("soon");
      head.append(code, title, left);

      const facts = document.createElement("dl");
      addFact(facts, "Date", e.date ? `${formatDate(e.date)}` : "Unknown, check the official PDF");
      addFact(facts, "Time", e.start ? `${formatTime(e.start)} to ${formatTime(e.end)}` : "Time unknown, check the official PDF");
      addFact(facts, "Place", e.place || "Check the official PDF");
      if (e.group) addFact(facts, "Group", e.group);

      li.append(head, facts);
      el.exams.append(li);
    }
  }

  function addFact(dl, name, value) {
    const dt = document.createElement("dt");
    dt.textContent = name;
    const dd = document.createElement("dd");
    dd.textContent = value;
    dl.append(dt, dd);
  }

  // Today's date in Riyadh, as yyyy-mm-dd.
  function todayInRiyadh() {
    return new Intl.DateTimeFormat("en-CA", { timeZone: TZ, year: "numeric", month: "2-digit", day: "2-digit" }).format(new Date());
  }

  function daysLeft(date) {
    if (!/^\d{4}-\d{2}-\d{2}$/.test(date || "")) return null;
    const ms = Date.parse(`${date}T00:00:00Z`) - Date.parse(`${todayInRiyadh()}T00:00:00Z`);
    return Math.round(ms / 86400000);
  }

  function daysLabel(days) {
    if (days === null) return "";
    if (days < 0) return "Done";
    if (days === 0) return "Today";
    if (days === 1) return "Tomorrow";
    return `In ${days} days`;
  }

  function formatDate(date) {
    const d = new Date(`${date}T12:00:00Z`);
    return new Intl.DateTimeFormat("en-GB", { timeZone: "UTC", weekday: "long", day: "numeric", month: "long", year: "numeric" }).format(d);
  }

  function formatTime(iso) {
    return new Intl.DateTimeFormat("en-US", { timeZone: TZ, hour: "numeric", minute: "2-digit" }).format(new Date(iso));
  }

  // ---------- Calendar file ----------

  function download() {
    const codes = [...new Set(selectedExams().map((e) => e.code))];
    const res = JSON.parse(globalThis.examsFinder.ics(codes, group));
    if (res.skipped && res.skipped.length) {
      el.skipped.textContent = `Left out of the file because their date or time couldn't be read: ${res.skipped.join(", ")}. Check them in the official schedule.`;
      el.skipped.hidden = false;
    }
    if (!res.added) return;

    const blob = new Blob([res.ics], { type: "text/calendar;charset=utf-8" });
    const url = URL.createObjectURL(blob);
    const a = document.createElement("a");
    a.href = url;
    a.download = "my-exams.ics";
    document.body.append(a);
    a.click();
    a.remove();
    setTimeout(() => URL.revokeObjectURL(url), 10000);
  }

  // ---------- Saved picks (this device only) ----------

  function loadChosen() {
    try { return JSON.parse(localStorage.getItem(STORE_KEY)) || []; } catch (_) { return []; }
  }

  function saveChosen() {
    try { localStorage.setItem(STORE_KEY, JSON.stringify([...chosen])); } catch (_) { /* private mode */ }
  }

  function loadGroup() {
    try { return localStorage.getItem(GROUP_KEY) || ""; } catch (_) { return ""; }
  }

  function saveGroup() {
    try { localStorage.setItem(GROUP_KEY, group); } catch (_) { /* private mode */ }
  }

  // ---------- Wiring ----------

  function setStatus(text, isError = false) {
    el.status.textContent = text;
    el.status.classList.toggle("error", isError);
  }

  el.file.addEventListener("change", () => {
    readFile(el.file.files[0]);
    el.file.value = ""; // so choosing the same file again still works
  });
  el.search.addEventListener("input", filterCourses);
  el.clear.addEventListener("click", () => {
    chosen.clear();
    saveChosen();
    for (const box of el.courses.querySelectorAll("input[type=checkbox]")) box.checked = false;
    renderExams();
  });
  el.download.addEventListener("click", download);

  for (const type of ["dragenter", "dragover"]) {
    el.drop.addEventListener(type, (ev) => { ev.preventDefault(); el.drop.classList.add("over"); });
  }
  for (const type of ["dragleave", "drop"]) {
    el.drop.addEventListener(type, () => el.drop.classList.remove("over"));
  }
  el.drop.addEventListener("drop", (ev) => {
    ev.preventDefault();
    if (!el.file.disabled) readFile(ev.dataTransfer.files[0]);
  });

  Promise.all([startReader(), loadExtra()])
    .then(async () => {
      el.file.disabled = false;
      if (!(await loadOfficial())) setStatus("Ready. Choose the exam schedule PDF.");
    })
    .catch((err) => {
      setStatus(`The reader couldn't start in this browser (${err.message}). Try an up-to-date Chrome, Safari, Edge or Firefox.`, true);
    });
})();
