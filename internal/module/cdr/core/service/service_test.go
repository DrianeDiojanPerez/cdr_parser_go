package service

import (
	"bytes"
	"os"
	"slices"
	"strings"
	"testing"

	"cdr_parser_go/internal/module/cdr/core/domain"
	"cdr_parser_go/internal/testcdr"
)

const root = "../../../../../"

func fixture(t *testing.T, name string) []byte {
	t.Helper()

	content, err := os.ReadFile(root + "tests/fixtures/" + name)
	if err != nil {
		t.Fatal(err)
	}

	return content
}

type namedInput struct {
	name  string
	input []byte
}

// The _decoded.txt and _decoded.sql files of each input hold the text and
// the SQL it must give.
func TestBinaryFilesGiveTheExpectedTextAndSQL(t *testing.T) {
	for _, c := range []namedInput{
		{"data", testcdr.Data()},
		{"binary_edge", testcdr.BinaryEdge()},
		{"voice", testcdr.Voice()},
	} {
		parsed := ParseCdrFile(c.input, []byte(c.name+"_decoded.txt"), domain.DefaultTable)

		if !bytes.Equal(parsed.DecodedText, fixture(t, c.name+"_decoded.txt")) {
			t.Errorf("%s: the decoded text differs", c.name)
		}

		if !bytes.Equal(parsed.SQL, fixture(t, c.name+"_decoded.sql")) {
			t.Errorf("%s: the SQL differs", c.name)
		}
	}
}

func TestStrictModeStopsAtAnUnknownField(t *testing.T) {
	parsed := ParseCdrFileStrict(testcdr.VoiceStops(), []byte("in.bin"), domain.DefaultTable)
	notes := strings.Join(parsed.Report.BinaryNotes, "\n")

	if !bytes.Equal(parsed.DecodedText, fixture(t, "voice_stops_decoded.txt")) {
		t.Error("the decoded text differs")
	}

	if parsed.Records != 1 || !strings.Contains(notes, "reading stopped at byte") {
		t.Errorf("records = %d, notes = %q", parsed.Records, notes)
	}
}

func TestAFileWithItsEndMissingIsMarkedAsCutShort(t *testing.T) {
	whole := testcdr.Voice()
	fromWhole := ParseCdrFile(whole, []byte("in.bin"), domain.DefaultTable)
	fromCut := ParseCdrFile(whole[:len(whole)-40], []byte("in.bin"), domain.DefaultTable)

	if fromWhole.Report.FileIsCutShort() || !fromCut.Report.FileIsCutShort() {
		t.Error("only the cut file must be marked as cut short")
	}

	if fromCut.Records >= fromWhole.Records {
		t.Errorf("cut gave %d records, whole gave %d", fromCut.Records, fromWhole.Records)
	}
}

func TestAnUnknownFieldIsNotedAndTheRestOfTheFileStillLoads(t *testing.T) {
	parsed := ParseCdrFile(testcdr.VoiceStops(), []byte("in.bin"), domain.DefaultTable)
	notes := strings.Join(parsed.Report.BinaryNotes, "\n")
	report := parsed.Report.Render("in.bin", parsed.Records)

	want := "record 2 at byte 69: field with tag context 1280 inside MOCallRecord is not in the " +
		"layout or is out of place, its bytes: 01"

	if parsed.Records != 3 || notes != want {
		t.Errorf("records = %d, notes = %q", parsed.Records, notes)
	}

	if !strings.Contains(report, "record 2 at byte 69: field with tag") || strings.Contains(report, "line ") {
		t.Errorf("report = %q", report)
	}
}

func TestBinaryProblemsAreNotedInTheReport(t *testing.T) {
	parsed := ParseCdrFile(testcdr.BinaryEdge(), []byte("in.bin"), domain.DefaultTable)
	notes := strings.Join(parsed.Report.BinaryNotes, "\n")

	if parsed.Records != 2 {
		t.Errorf("records = %d", parsed.Records)
	}

	for _, part := range []string{
		"GGSNPDPRecord (tag context 21) at byte 0 is not loaded",
		"tag context 127 inside PGWRecord is not in the layout",
		"reading stopped at byte",
	} {
		if !strings.Contains(notes, part) {
			t.Errorf("notes do not hold %q", part)
		}
	}
}

func TestTextInputIsNotTakenForBinary(t *testing.T) {
	parsed := ParseCdrFile([]byte("MOCallRecord ::= {\n}\n"), []byte("in.txt"), domain.DefaultTable)

	if parsed.Records != 1 || parsed.DecodedText != nil {
		t.Errorf("records = %d, decoded text = %q", parsed.Records, parsed.DecodedText)
	}
}

func TestAProblemInATextDumpNamesItsLineAndRecord(t *testing.T) {
	text := "LocUpdateHLRRecord ::= {\n    recordType: 12\n}\nMOCallRecord ::= {\n    servedIMSI\n}\n"
	parsed := ParseCdrFile([]byte(text), []byte("dump.txt"), domain.DefaultTable)
	report := parsed.Report.Render("dump.txt", parsed.Records)

	for _, part := range []string{
		"line 1, record 1 (LocUpdateHLRRecord): ",
		"line 5, record 2 (MOCallRecord): ",
		"\n    servedIMSI\n",
	} {
		if !strings.Contains(report, part) {
			t.Errorf("report does not hold %q:\n%s", part, report)
		}
	}
}

func nextRandom(seed *uint32) uint32 {
	*seed = *seed*1_103_515_245 + 12_345

	return *seed >> 16
}

func wantAllCoresMatchOneCore(t *testing.T, input []byte) {
	t.Helper()

	split := ParseCdrFile(input, []byte("in.bin"), domain.DefaultTable)
	whole := ParseCdrFileOnOneCore(input, []byte("in.bin"), domain.DefaultTable)

	isSame := split.Records == whole.Records &&
		bytes.Equal(split.DecodedText, whole.DecodedText) &&
		bytes.Equal(split.SQL, whole.SQL) &&
		bytes.Equal(split.RowBinary, whole.RowBinary) &&
		split.Report.Render("in.bin", split.Records) == whole.Report.Render("in.bin", whole.Records) &&
		split.Report.FileIsCutShort() == whole.Report.FileIsCutShort()

	if !isSame {
		t.Fatalf("all cores gave %d records, one core gave %d, or their outputs differ", split.Records, whole.Records)
	}
}

func TestParsingOnAllCoresGivesTheSameAsOnOneCore(t *testing.T) {
	for _, c := range []namedInput{
		{"voice", testcdr.Voice()},
		{"voice_stops", testcdr.VoiceStops()},
		{"data", testcdr.Data()},
		{"binary_edge", testcdr.BinaryEdge()},
	} {
		many := bytes.Repeat(c.input, 400)
		parsed := ParseCdrFile(many, []byte("in.bin"), domain.DefaultTable)

		if parsed.Records <= 700 {
			t.Errorf("%s gave %d records", c.name, parsed.Records)
		}

		wantAllCoresMatchOneCore(t, many)
	}
}

func TestParsingDamagedFilesOnAllCoresGivesTheSameAsOnOneCore(t *testing.T) {
	original := bytes.Repeat(testcdr.VoiceStops(), 200)
	seed := uint32(23)

	for round := range 40 {
		input := slices.Clone(original)

		for range 1 + round%5 {
			at := int(nextRandom(&seed)) * 7 % len(input)

			switch round % 3 {
			case 0:
				input[at] ^= 1 << (nextRandom(&seed) % 8)
			case 1:
				input[at] = byte(nextRandom(&seed))
			default:
				input = slices.Delete(input, at, at+1)
			}
		}

		wantAllCoresMatchOneCore(t, input)
	}
}

func TestRowsForClickhouseHoldTheSameValuesAsTheSQL(t *testing.T) {
	parsed := ParseCdrFile(testcdr.Voice(), []byte("voice.bin"), domain.DefaultTable)

	columns, err := domain.ColumnsFromRowBinary(parsed.RowBinary)
	if err != nil {
		t.Fatal(err)
	}

	lines := strings.Split(strings.TrimRight(string(parsed.SQL), "\n"), "\n")

	if len(columns[0]) != parsed.Records || len(lines) != parsed.Records {
		t.Fatalf("rows = %d, lines = %d, records = %d", len(columns[0]), len(lines), parsed.Records)
	}

	for row, line := range lines {
		values := make([]string, domain.ColumnCount)

		for column := range columns {
			values[column] = "'" + domain.Lossy(columns[column][row]) + "'"
		}

		if string(columns[0][row]) != "voice.bin" {
			t.Errorf("row %d has file name %q", row, columns[0][row])
		}

		if !strings.HasSuffix(line, " values ("+strings.Join(values, ",")+");") {
			t.Errorf("row %d does not match its SQL line", row)
		}
	}
}

func TestALongValueKeepsItsLength(t *testing.T) {
	name := strings.Repeat("n", 300)
	text := "MOCallRecord ::= {\n    recordType: 0\n}\n"
	parsed := ParseCdrFile([]byte(text), []byte(name), domain.DefaultTable)

	columns, err := domain.ColumnsFromRowBinary(parsed.RowBinary)
	if err != nil {
		t.Fatal(err)
	}

	if string(columns[0][0]) != name {
		t.Errorf("file name has %d letters", len(columns[0][0]))
	}
}

func TestRowsThatAreCutGiveAnError(t *testing.T) {
	parsed := ParseCdrFile(testcdr.Voice(), []byte("voice.bin"), domain.DefaultTable)

	for _, cut := range []int{1, 7, len(parsed.RowBinary) - 1} {
		if _, err := domain.ColumnsFromRowBinary(parsed.RowBinary[:cut]); err == nil {
			t.Errorf("a cut at %d gave no error", cut)
		}
	}
}

func TestColumnNamesMatchTheTableThatJustLoadCreates(t *testing.T) {
	sql, err := os.ReadFile(root + "docker/create_table.sql")
	if err != nil {
		t.Fatal(err)
	}

	var inTable []string

	for line := range strings.Lines(string(sql)) {
		if name, isColumn := strings.CutPrefix(strings.TrimSpace(line), "`"); isColumn {
			name, _, _ = strings.Cut(name, "`")
			inTable = append(inTable, name)
		}
	}

	inProgram := strings.Split(domain.Columns, ",")

	for at := range inProgram {
		inProgram[at] = strings.TrimSpace(inProgram[at])
	}

	if !slices.Equal(inProgram, inTable) {
		t.Errorf("program has %q, table has %q", inProgram, inTable)
	}
}
