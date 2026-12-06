// Package tasks parses and edits the task list of a task card or tasks.md.
//
// Agents are unreliable at reproducing exact markdown. These helpers change
// one task at a time and preserve everything else in the file: line endings
// (LF or CRLF), a UTF-8 BOM, indentation and unrelated prose. Nothing is
// rewritten wholesale, so a Windows checkout keeps its CRLF and a card edited
// in an IDE does not turn into a full-file diff.
package tasks

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"speckeep/src/internal/scoperef"
)

// Task is one "- [ ] T1.1 …" entry with its continuation lines.
type Task struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Done    bool     `json:"done"`
	Touches []string `json:"touches,omitempty"`
	Proof   string   `json:"proof,omitempty"`
	Line    int      `json:"line"`
	End     int      `json:"end"`
	Indent  string   `json:"-"`
}

var (
	taskPattern = regexp.MustCompile(`^([ \t]*)[-*][ \t]+\[([ xX])\][ \t]+(\S+)[ \t]*(.*)$`)
	headingPatt = regexp.MustCompile(`^#{1,6}[ \t]`)
	touchesPatt = regexp.MustCompile(`(?i)Touches?:[ \t]*(.+)`)
	proofPatt   = regexp.MustCompile(`(?i)Proof:[ \t]*(.*)$`)
	taskIDPatt  = regexp.MustCompile(`^([A-Za-z]+)(\d+)\.(\d+)$`)
	ErrTaskMiss = errors.New("task not found")
	ErrNoTaskID = errors.New("no task id")
)

// Document is a parsed markdown file ready for a single in-place edit.
type Document struct {
	Path     string
	Lines    []string
	Newline  string
	BOM      bool
	Modified bool
}

// Parse reads path and returns a document that keeps its original line
// endings and BOM. The file is not written until Save is called.
func Parse(path string) (*Document, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	doc := &Document{Path: path, Newline: "\n"}
	text := string(content)
	if strings.HasPrefix(text, "\ufeff") {
		doc.BOM = true
		text = strings.TrimPrefix(text, "\ufeff")
	}
	if strings.Contains(text, "\r\n") {
		doc.Newline = "\r\n"
		text = strings.ReplaceAll(text, "\r\n", "\n")
	}
	doc.Lines = strings.Split(text, "\n")
	return doc, nil
}

// Save writes the document back atomically, restoring its BOM and line
// endings. A reader holding the file open on Windows makes the rename fail:
// that error is reported as an actionable "close the file" message.
func (d *Document) Save() error {
	if !d.Modified {
		return nil
	}
	text := strings.Join(d.Lines, d.Newline)
	if d.BOM {
		text = "\ufeff" + text
	}
	dir := filepath.Dir(d.Path)
	tmp, err := os.CreateTemp(dir, ".speckeep-tmp-*")
	if err != nil {
		return fmt.Errorf("write %s: %w", d.Path, err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.WriteString(text); err != nil {
		tmp.Close()
		return fmt.Errorf("write %s: %w", d.Path, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("write %s: %w", d.Path, err)
	}
	if err := os.Chmod(tmpName, 0o644); err != nil && !os.IsPermission(err) {
		return fmt.Errorf("write %s: %w", d.Path, err)
	}
	if err := os.Rename(tmpName, d.Path); err != nil {
		if isLocked(err) {
			return fmt.Errorf("cannot update %s: the file is open in another program — close it and retry", d.Path)
		}
		return fmt.Errorf("write %s: %w", d.Path, err)
	}
	d.Modified = false
	return nil
}

func isLocked(err error) bool {
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "being used by another process") ||
		strings.Contains(message, "access is denied") ||
		strings.Contains(message, "permission denied")
}

// Tasks returns every task in document order.
func (d *Document) Tasks() []Task {
	var out []Task
	for i := 0; i < len(d.Lines); i++ {
		match := taskPattern.FindStringSubmatch(d.Lines[i])
		if match == nil {
			continue
		}
		task := Task{
			Indent: match[1],
			Done:   !strings.EqualFold(match[2], " "),
			ID:     match[3],
			Line:   i,
			End:    i + 1,
		}
		rest := match[4]
		if idx := strings.Index(rest, "—"); idx >= 0 {
			task.Title = strings.TrimSpace(rest[:idx])
			rest = rest[idx:]
		} else {
			task.Title = strings.TrimSpace(rest)
		}
		if idx := touchesPatt.FindStringIndex(task.Title); idx != nil {
			task.Title = strings.TrimSpace(task.Title[:idx[0]])
		}
		block := []string{rest}
		for j := i + 1; j < len(d.Lines); j++ {
			line := d.Lines[j]
			if taskPattern.MatchString(line) || headingPatt.MatchString(line) {
				break
			}
			if strings.TrimSpace(line) == "" {
				break
			}
			if leadingSpaces(line) <= len(task.Indent) {
				break
			}
			block = append(block, line)
			task.End = j + 1
		}
		task.Touches = extractTouches(strings.Join(block, " "))
		task.Proof = extractProof(block)
		out = append(out, task)
	}
	return out
}

// Find returns the task with the given id.
func (d *Document) Find(id string) (Task, error) {
	if strings.TrimSpace(id) == "" {
		return Task{}, ErrNoTaskID
	}
	for _, task := range d.Tasks() {
		if strings.EqualFold(task.ID, id) {
			return task, nil
		}
	}
	return Task{}, fmt.Errorf("%w: %s", ErrTaskMiss, id)
}

// Close marks a task done and records its proof. The proof is validated by the
// caller; here it is only stored exactly as authored.
func (d *Document) Close(id, proof string) (Task, error) {
	task, err := d.Find(id)
	if err != nil {
		return Task{}, err
	}
	d.Lines[task.Line] = setCheckbox(d.Lines[task.Line], true)
	if strings.TrimSpace(proof) == "" {
		d.Modified = true
		task.Done = true
		return task, nil
	}
	proofLine := proofIndent(d, task) + "Proof: " + strings.TrimSpace(proof)
	replaced := false
	for i := task.Line + 1; i < task.End; i++ {
		if proofPatt.MatchString(d.Lines[i]) {
			d.Lines[i] = proofLine
			replaced = true
			break
		}
	}
	if !replaced {
		d.Lines = insertLine(d.Lines, task.Line+1, proofLine)
	}
	d.Modified = true
	task.Done = true
	task.Proof = strings.TrimSpace(proof)
	return task, nil
}

// Reopen flips a task back to open and drops its proof line, so the card never
// claims evidence for work that is no longer done.
func (d *Document) Reopen(id string) (Task, error) {
	task, err := d.Find(id)
	if err != nil {
		return Task{}, err
	}
	d.Lines[task.Line] = setCheckbox(d.Lines[task.Line], false)
	for i := task.End - 1; i > task.Line; i-- {
		if proofPatt.MatchString(d.Lines[i]) {
			d.Lines = append(d.Lines[:i], d.Lines[i+1:]...)
		}
	}
	d.Modified = true
	task.Done = false
	task.Proof = ""
	return task, nil
}

// Add appends a task to the end of the existing list, reusing the last task's
// phase and continuing its numbering.
func (d *Document) Add(title string, touches, proof []string) (Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return Task{}, errors.New("task title is empty")
	}
	all := d.Tasks()
	prev, hasPrev := Task{}, false
	if len(all) > 0 {
		prev = all[len(all)-1]
		hasPrev = true
	}
	id := nextTaskID(all)
	indent := ""
	insertAt := -1
	if hasPrev {
		indent = prev.Indent
		insertAt = prev.End
	} else {
		insertAt = d.tasksSectionEnd()
	}
	header := indent + "- [ ] " + id + " " + title
	if len(touches) > 0 {
		header += " — Touches: " + strings.Join(touches, ", ")
	}
	added := []string{header}
	if len(proof) > 0 {
		added = append(added, indent+"      Proof: "+strings.Join(proof, " "))
	}
	if insertAt < 0 || insertAt > len(d.Lines) {
		insertAt = len(d.Lines)
	}
	d.Lines = append(d.Lines[:insertAt], append(added, d.Lines[insertAt:]...)...)
	d.Modified = true
	return Task{
		ID:      id,
		Title:   title,
		Touches: touches,
		Proof:   strings.Join(proof, " "),
		Line:    insertAt,
		End:     insertAt + len(added),
		Indent:  indent,
	}, nil
}

// tasksSectionEnd returns the line index just after the last task, or after a
// "## Tasks" heading when the list is still empty.
func (d *Document) tasksSectionEnd() int {
	for i := len(d.Lines) - 1; i >= 0; i-- {
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(d.Lines[i])), "## tasks") {
			return i + 1
		}
	}
	return len(d.Lines)
}

func nextTaskID(all []Task) string {
	if len(all) == 0 {
		return "T1.1"
	}
	last := all[len(all)-1]
	match := taskIDPatt.FindStringSubmatch(last.ID)
	if match == nil {
		return last.ID + ".1"
	}
	prefix, phase := match[1], match[2]
	maxMinor := 0
	for _, task := range all {
		m := taskIDPatt.FindStringSubmatch(task.ID)
		if m == nil || m[1] != prefix || m[2] != phase {
			continue
		}
		if minor, err := strconv.Atoi(m[3]); err == nil && minor > maxMinor {
			maxMinor = minor
		}
	}
	return fmt.Sprintf("%s%s.%d", prefix, phase, maxMinor+1)
}

// ValidateProof checks the shape of "kind path [anchor]" and, for commands,
// requires an explicit zero exit code. A proof that cannot be checked is not a
// proof.
//
// The kinds match trace and rules.md: code, test, docs (doc is an accepted
// alias), chore, command, manual. manual still needs a real path — a screenshot
// or a report — so `speckeep trace` resolves a file instead of reading the rest
// of the sentence as one.
func ValidateProof(root, proof string) error {
	fields := strings.Fields(strings.TrimSpace(proof))
	if len(fields) == 0 {
		return errors.New("proof is empty")
	}
	kind := strings.ToLower(fields[0])
	switch kind {
	case "code", "test", "docs", "doc", "chore", "manual":
		if len(fields) < 2 {
			return fmt.Errorf("proof %q needs a path, e.g. %s internal/export/handler.go ExportHandler", proof, kind)
		}
		path := filepath.Join(root, filepath.FromSlash(strings.ReplaceAll(fields[1], "\\", "/")))
		info, err := os.Stat(path)
		if err != nil {
			return fmt.Errorf("proof path %q does not exist under the project root", fields[1])
		}
		// trace resolves a proof to a file; a directory would be reported as
		// missing, so reject it here instead of writing a proof that cannot
		// be checked.
		if info.IsDir() {
			return fmt.Errorf("proof path %q is a directory; point at the test or artifact file", fields[1])
		}
		return nil
	case "command":
		if len(fields) < 3 {
			return fmt.Errorf("proof %q needs an exit code and a command, e.g. command exit=0 go test ./...", proof)
		}
		if !strings.HasPrefix(fields[1], "exit=") {
			return fmt.Errorf("proof %q must state exit=0, e.g. command exit=0 go test ./...", proof)
		}
		if strings.TrimPrefix(fields[1], "exit=") != "0" {
			return fmt.Errorf("proof %q records a non-zero exit; a failing command is not proof", proof)
		}
		return nil
	default:
		return fmt.Errorf("unknown proof kind %q: use code, test, docs, chore, command, or manual <path>", kind)
	}
}

// ScopeIn returns the Scope In: entries of the card, or nil when the document
// has no Scope section. The localized "Границы" heading is accepted too.
func (d *Document) ScopeIn() []string {
	return scoperef.In(d.scopeBody())
}

// OutsideScope returns the touches no Scope In: entry covers. It is empty when
// the document declares no scope, so tasks.md edits never invent a warning.
func (d *Document) OutsideScope(touches []string) []string {
	scope := d.ScopeIn()
	if len(scope) == 0 {
		return nil
	}
	return scoperef.Outside(touches, scope)
}

func (d *Document) scopeBody() string {
	var body []string
	inScope := false
	for _, line := range d.Lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			title := strings.TrimSpace(strings.TrimLeft(trimmed, "#"))
			inScope = scopeHeading(title)
			continue
		}
		if inScope {
			body = append(body, line)
		}
	}
	return strings.Join(body, "\n")
}

// IsScopeHeading reports whether a markdown heading line starts the Scope
// section ("## Scope", "## Границы").
func IsScopeHeading(line string) bool {
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, "#") {
		return false
	}
	return scopeHeading(strings.TrimSpace(strings.TrimLeft(trimmed, "#")))
}

func scopeHeading(title string) bool {
	lower := strings.ToLower(strings.TrimSpace(title))
	return strings.HasPrefix(lower, "scope") ||
		strings.HasPrefix(lower, "границ") ||
		strings.HasPrefix(lower, "област")
}

// TouchesRequirement reports whether the touched paths look well formed. It is
// a light check so `task add` cannot write an empty or absolute Touches value.
func TouchesRequirement(touches []string) error {
	if len(touches) == 0 {
		return nil
	}
	for _, touch := range touches {
		value := strings.TrimSpace(touch)
		if value == "" {
			return errors.New("touches contains an empty path")
		}
		if filepath.IsAbs(value) || strings.HasPrefix(value, "/") {
			return fmt.Errorf("touches path %q must be repo-relative", value)
		}
		if strings.Contains(value, "..") {
			return fmt.Errorf("touches path %q must stay inside the repository", value)
		}
	}
	return nil
}

func setCheckbox(line string, done bool) string {
	match := taskPattern.FindStringSubmatchIndex(line)
	if match == nil {
		return line
	}
	// Group 2 is the checkbox character.
	start, end := match[4], match[5]
	box := " "
	if done {
		box = "x"
	}
	return line[:start] + box + line[end:]
}

// proofIndent mirrors the indentation of an existing continuation line, so an
// inserted Proof: lines up with what the author already wrote.
func proofIndent(d *Document, task Task) string {
	for i := task.Line + 1; i < task.End; i++ {
		if proofPatt.MatchString(d.Lines[i]) {
			return leadingWhitespace(d.Lines[i])
		}
	}
	return task.Indent + "      "
}

func leadingWhitespace(line string) string {
	for i, r := range line {
		if r != ' ' && r != '\t' {
			return line[:i]
		}
	}
	return ""
}

func leadingSpaces(line string) int {
	count := 0
	for _, r := range line {
		switch r {
		case ' ':
			count++
		case '\t':
			count += 4
		default:
			return count
		}
	}
	return count
}

func insertLine(lines []string, at int, line string) []string {
	if at < 0 || at > len(lines) {
		at = len(lines)
	}
	lines = append(lines, "")
	copy(lines[at+1:], lines[at:])
	lines[at] = line
	return lines
}

func extractTouches(text string) []string {
	match := touchesPatt.FindStringSubmatch(text)
	if match == nil {
		return nil
	}
	raw := strings.TrimSpace(match[1])
	if idx := strings.Index(raw, "Proof:"); idx >= 0 {
		raw = raw[:idx]
	}
	if idx := strings.Index(strings.ToLower(raw), "proof:"); idx >= 0 {
		raw = raw[:idx]
	}
	raw = strings.TrimRight(raw, ".")
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		value := strings.TrimSpace(strings.Trim(part, "`"))
		if value != "" {
			out = append(out, value)
		}
	}
	return out
}

func extractProof(block []string) string {
	for _, line := range block {
		match := proofPatt.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		return strings.TrimSpace(match[1])
	}
	return ""
}

// DroppedEntry is one task removed from the plan, with the reason.
type DroppedEntry struct {
	ID     string `json:"id"`
	Title  string `json:"title,omitempty"`
	Reason string `json:"reason,omitempty"`
}

var droppedLinePattern = regexp.MustCompile(`(?i)^\s*[-*]\s+(T\d+(?:\.\d+)?)\s+(.*)$`)
var droppedReasonPattern = regexp.MustCompile(`(?i)^(.*?)\s+—\s+dropped:\s*(.*)$`)

// Dropped returns the entries under the ## Dropped section (## Отброшено is
// accepted too).
func (d *Document) Dropped() []DroppedEntry {
	var out []DroppedEntry
	inSection := false
	for _, line := range d.Lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			inSection = droppedHeading(trimmed)
			continue
		}
		if !inSection {
			continue
		}
		match := droppedLinePattern.FindStringSubmatch(trimmed)
		if match == nil {
			continue
		}
		entry := DroppedEntry{ID: match[1], Title: strings.TrimSpace(match[2])}
		if reason := droppedReasonPattern.FindStringSubmatch(entry.Title); reason != nil {
			entry.Title = strings.TrimSpace(reason[1])
			entry.Reason = strings.TrimSpace(reason[2])
		}
		out = append(out, entry)
	}
	return out
}

// Drop removes a task from the plan, records it under ## Dropped with a
// reason, and removes its id from acceptance coverage. It returns the removed
// task and the acceptance criteria that no longer map to any task.
func (d *Document) Drop(id, reason string) (Task, []string, error) {
	task, err := d.Find(id)
	if err != nil {
		return Task{}, nil, err
	}
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return Task{}, nil, errors.New("drop reason is required")
	}
	d.Lines = append(d.Lines[:task.Line], d.Lines[task.End:]...)
	empty := d.removeFromCoverage(id)
	d.appendDropped(task.ID, task.Title, reason)
	d.Modified = true
	return task, empty, nil
}

// Edit rewrites a task's title and/or Touches: without touching its checkbox,
// id, proof or continuation lines. At least one of title or touches must be
// supplied.
func (d *Document) Edit(id, title string, touches []string) (Task, error) {
	task, err := d.Find(id)
	if err != nil {
		return Task{}, err
	}
	title = strings.TrimSpace(title)
	if title == "" && touches == nil {
		return Task{}, errors.New("nothing to edit: pass a title or touches")
	}
	if title == "" {
		title = task.Title
	}
	line := task.Indent + "- [" + checkboxOf(d.Lines[task.Line]) + "] " + task.ID + " " + title
	effectiveTouches := task.Touches
	if touches != nil {
		effectiveTouches = touches
	}
	if len(effectiveTouches) > 0 {
		line += " — Touches: " + strings.Join(effectiveTouches, ", ")
	}
	d.Lines[task.Line] = line
	d.Modified = true
	task.Title = title
	task.Touches = effectiveTouches
	return task, nil
}

func checkboxOf(line string) string {
	match := taskPattern.FindStringSubmatch(line)
	if match == nil {
		return " "
	}
	return match[2]
}

// removeFromCoverage removes one task id from ## Acceptance Coverage and
// returns the AC ids left without any task.
func (d *Document) removeFromCoverage(id string) []string {
	var empty []string
	inSection := false
	token := regexp.MustCompile(`\b` + regexp.QuoteMeta(id) + `\b`)
	for i, line := range d.Lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			inSection = coverageHeading(trimmed)
			continue
		}
		if !inSection || !token.MatchString(line) {
			continue
		}
		d.Lines[i] = stripTaskFromCoverageLine(line, token)
		arrow := strings.Index(d.Lines[i], "->")
		if arrow < 0 {
			continue
		}
		ac := acRefPattern.FindString(d.Lines[i][:arrow])
		if ac != "" && !taskRefPattern.MatchString(d.Lines[i][arrow+2:]) {
			empty = append(empty, ac)
		}
	}
	return empty
}

var (
	acRefPattern   = regexp.MustCompile(`AC-[0-9][0-9][0-9]`)
	taskRefPattern = regexp.MustCompile(`\bT[0-9]+\.[0-9]+\b`)
)

func stripTaskFromCoverageLine(line string, token *regexp.Regexp) string {
	arrow := strings.Index(line, "->")
	if arrow < 0 {
		return strings.TrimRight(token.ReplaceAllString(line, ""), " ,")
	}
	prefix := line[:arrow+2]
	var refs []string
	for _, part := range strings.Split(line[arrow+2:], ",") {
		value := strings.TrimSpace(part)
		if value == "" || token.MatchString(value) {
			continue
		}
		refs = append(refs, value)
	}
	if len(refs) == 0 {
		return prefix
	}
	return prefix + " " + strings.Join(refs, ", ")
}

func (d *Document) appendDropped(id, title, reason string) {
	entry := "- " + id + " " + strings.TrimSpace(title) + " — dropped: " + reason
	heading := -1
	for i, line := range d.Lines {
		if droppedHeading(strings.TrimSpace(line)) {
			heading = i
			break
		}
	}
	if heading < 0 {
		for len(d.Lines) > 0 && strings.TrimSpace(d.Lines[len(d.Lines)-1]) == "" {
			d.Lines = d.Lines[:len(d.Lines)-1]
		}
		d.Lines = append(d.Lines, "", "## Dropped", entry, "")
		return
	}
	insertAt := heading + 1
	for i := heading + 1; i < len(d.Lines); i++ {
		trimmed := strings.TrimSpace(d.Lines[i])
		if strings.HasPrefix(trimmed, "#") {
			break
		}
		if trimmed == "" {
			continue
		}
		insertAt = i + 1
	}
	d.Lines = insertLine(d.Lines, insertAt, entry)
}

func droppedHeading(line string) bool {
	title := strings.ToLower(strings.TrimSpace(strings.TrimLeft(line, "#")))
	return strings.HasPrefix(title, "dropped") || strings.HasPrefix(title, "отброшено") || strings.HasPrefix(title, "снято")
}

func coverageHeading(line string) bool {
	title := strings.ToLower(strings.TrimSpace(strings.TrimLeft(line, "#")))
	return strings.HasPrefix(title, "acceptance coverage") ||
		strings.HasPrefix(title, "покрытие")
}
