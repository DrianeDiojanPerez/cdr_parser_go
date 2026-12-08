package domain

import (
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"unicode/utf8"
)

type SkipReason int

const (
	MissingValue SkipReason = iota
	EmptyValue
	UnsupportedBlock
	OutsideRecord
	RecordCutShort
	RecordNeverClosed
)

func (reason SkipReason) Describe() string {
	switch reason {
	case MissingValue:
		return "field name has no ':' and value after it, line not loaded"
	case EmptyValue:
		return "field has an empty value"
	case UnsupportedBlock:
		return "line is inside a block that is not a known record type"
	case OutsideRecord:
		return "text is outside any record, not loaded"
	case RecordCutShort:
		return "record had no closing brace, written with the fields read so far"
	default:
		return "record was still open at end of file, not written"
	}
}

type RecordRef struct {
	Number int
	Name   string
}

type Skipped struct {
	LineNumber int
	Record     *RecordRef
	Reason     SkipReason
	Text       string
}

type Report struct {
	Skipped                   []Skipped
	FieldsNotLoaded           map[string]int
	ReadFromBinary            bool
	BinaryNotes               []string
	BinaryReadingStoppedEarly bool
	CurrentRecord             *RecordRef
}

// Lossy turns bytes into text with one replacement character for each
// broken UTF-8 sequence. Go's own conversion gives one for each broken byte.
func Lossy(text []byte) string {
	if utf8.Valid(text) {
		return string(text)
	}

	var out strings.Builder

	for len(text) > 0 {
		r, size := utf8.DecodeRune(text)

		if r != utf8.RuneError || size > 1 {
			out.Write(text[:size])
			text = text[size:]

			continue
		}

		out.WriteRune(utf8.RuneError)
		text = text[brokenSequenceLength(text):]
	}

	return out.String()
}

func brokenSequenceLength(text []byte) int {
	isContinuation := func(at int, low, high byte) bool {
		return at < len(text) && text[at] >= low && text[at] <= high
	}

	first := text[0]

	var low, high byte = 0x80, 0xBF
	var length int

	switch {
	case first >= 0xC2 && first <= 0xDF:
		return 1
	case first == 0xE0:
		low, length = 0xA0, 3
	case first == 0xED:
		high, length = 0x9F, 3
	case first >= 0xE1 && first <= 0xEF:
		length = 3
	case first == 0xF0:
		low, length = 0x90, 4
	case first == 0xF4:
		high, length = 0x8F, 4
	case first >= 0xF1 && first <= 0xF3:
		length = 4
	default:
		return 1
	}

	if !isContinuation(1, low, high) {
		return 1
	}

	for at := 2; at < length; at++ {
		if !isContinuation(at, 0x80, 0xBF) {
			return at
		}
	}

	return length
}

func printable(text []byte) string {
	return strings.TrimSpace(Lossy(text))
}

func (report *Report) Skip(lineNumber int, reason SkipReason, text []byte) {
	printed := printable(text)

	record := ""
	if report.CurrentRecord != nil {
		record = fmt.Sprintf("%d (%s)", report.CurrentRecord.Number, report.CurrentRecord.Name)
	}

	slog.Warn(reason.Describe(), "line", lineNumber, "record", record, "text", printed)

	skipped := Skipped{LineNumber: lineNumber, Reason: reason, Text: printed}

	if report.CurrentRecord != nil {
		current := *report.CurrentRecord
		skipped.Record = &current
	}

	report.Skipped = append(report.Skipped, skipped)
}

func (report *Report) ProblemCount() int {
	return len(report.Skipped) + len(report.BinaryNotes)
}

func (report *Report) FileIsCutShort() bool {
	for _, skipped := range report.Skipped {
		if skipped.Reason == RecordNeverClosed {
			return true
		}
	}

	return report.BinaryReadingStoppedEarly
}

func (report *Report) AddBinaryNotes(notes []string) {
	report.ReadFromBinary = true

	for _, note := range notes {
		slog.Warn(note)
	}

	report.BinaryNotes = notes
}

func (report *Report) CountFieldNotLoaded(name string) {
	if report.FieldsNotLoaded == nil {
		report.FieldsNotLoaded = make(map[string]int)
	}

	report.FieldsNotLoaded[name]++
}

func (report *Report) CountUnknownLine(line []byte) {
	printed := printable(line)

	if printed == "" || printed == "}" || strings.Contains(printed, "::=") {
		return
	}

	name, _, found := strings.Cut(printed, ":")

	if !found {
		report.CountFieldNotLoaded("(line with no field name)")

		return
	}

	report.CountFieldNotLoaded(strings.TrimSpace(name))
}

// A binary file has no lines, so there the record number is the only
// way to find the place again.
func (report *Report) placeOf(skipped Skipped) string {
	switch {
	case skipped.Record != nil && report.ReadFromBinary:
		return fmt.Sprintf("record %d (%s)", skipped.Record.Number, skipped.Record.Name)
	case skipped.Record != nil:
		return fmt.Sprintf("line %d, record %d (%s)", skipped.LineNumber, skipped.Record.Number, skipped.Record.Name)
	case report.ReadFromBinary:
		return "outside any record"
	default:
		return fmt.Sprintf("line %d", skipped.LineNumber)
	}
}

func (report *Report) Render(input string, records int) string {
	var out strings.Builder

	fmt.Fprintf(&out, "Skip report for %s\n", input)
	fmt.Fprintf(&out, "Records written: %d\n", records)
	fmt.Fprintf(&out, "Problems found: %d\n", report.ProblemCount())
	fmt.Fprintf(&out, "Field names read but not loaded: %d\n", len(report.FieldsNotLoaded))

	if report.ReadFromBinary {
		out.WriteString("Input was a binary file. Each problem names the record it is in, counted from the start of the file.\n")
		out.WriteString("\n== Notes from reading the binary file ==\n")

		if len(report.BinaryNotes) == 0 {
			out.WriteString("none\n")
		}

		for _, note := range report.BinaryNotes {
			out.WriteString(note)
			out.WriteByte('\n')
		}
	}

	out.WriteString("\n== Problems, in file order ==\n")

	if len(report.Skipped) == 0 {
		out.WriteString("none\n")
	}

	for _, skipped := range report.Skipped {
		fmt.Fprintf(&out, "%s: %s\n    %s\n", report.placeOf(skipped), skipped.Reason.Describe(), skipped.Text)
	}

	out.WriteString("\n== Fields in the file that go to no column (name, times seen) ==\n")

	if len(report.FieldsNotLoaded) == 0 {
		out.WriteString("none\n")
	}

	names := make([]string, 0, len(report.FieldsNotLoaded))
	for name := range report.FieldsNotLoaded {
		names = append(names, name)
	}

	sort.Strings(names)

	for _, name := range names {
		fmt.Fprintf(&out, "%s  %d\n", name, report.FieldsNotLoaded[name])
	}

	return out.String()
}
