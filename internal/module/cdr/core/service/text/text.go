package text

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"

	"cdr_parser_go/internal/module/cdr/core/domain"
)

var recordStarts = [][]byte{
	[]byte("MOCallRecord ::="),
	[]byte("MTCallRecord ::="),
	[]byte("MOSMSRecord ::="),
	[]byte("MTSMSRecord ::="),
	[]byte("SGSNPDPRecord ::="),
	[]byte("MOECallRecord ::="),
	[]byte("MCFCallRecord ::="),
	[]byte("SGWRecord ::="),
	[]byte("PGWRecord ::="),
	[]byte("OutGatewayRecord ::="),
	[]byte("HLRIntRecord ::="),
	[]byte("IncGatewayRecord ::="),
	[]byte("TermCAMELIntRecord ::="),
	[]byte("USSDRecord ::="),
	[]byte("SSActionRecord ::="),
	[]byte("ROAMRecord ::="),
	[]byte("CommonEquipRecord ::="),
}

var namedAtTopLevel = []string{"mtcallrecord", "mocallrecord", "mtsmsrecord", "mosmsrecord"}

var (
	blockStart = []byte("::=")
	blockEnd   = []byte("}")
)

func firstWordOfLine(line []byte) []byte {
	if end := bytes.IndexByte(line, ' '); end >= 0 {
		return line[:end]
	}

	return line
}

func isRecordStart(line []byte) bool {
	for _, start := range recordStarts {
		if bytes.Contains(line, start) {
			return true
		}
	}

	return false
}

func lowerASCII(text []byte) string {
	lowered := make([]byte, len(text))

	for i, char := range text {
		if char >= 'A' && char <= 'Z' {
			char += 'a' - 'A'
		}

		lowered[i] = char
	}

	return string(lowered)
}

func isUnsupportedBlock(line []byte) bool {
	name := lowerASCII(firstWordOfLine(line))

	for _, known := range namedAtTopLevel {
		if known == name {
			return false
		}
	}

	return true
}

func ParseCdrText(input, filename []byte, table string) domain.Parsed {
	slog.Info("parsing started", "bytes", len(input), "table", table)

	parsed, _ := ParsePiece(input, filename, table, PieceStart{})

	slog.Info("parsing finished", "records", parsed.Records, "problems", len(parsed.Report.Skipped))

	return parsed
}

type PieceStart struct {
	LinesBefore   int
	RecordsBefore int
}

// ParsePiece returns the result and if the text ended between two records.
// A piece that ends inside a record cannot be parsed apart from the rest.
func ParsePiece(input, filename []byte, table string, start PieceStart) (domain.Parsed, bool) {
	reader := newLineReader(input)
	parsed := domain.Parsed{}
	record := domain.Record{}
	recordStartLine := 0
	recordNumber := start.RecordsBefore
	inRecord := false
	skipping := false
	depth := 0
	debug := slog.Default().Enabled(context.Background(), slog.LevelDebug)

	write := func() {
		parsed.SQL = record.AppendInsertStatement(table, parsed.SQL)
		parsed.RowBinary = record.AppendRowBinary(parsed.RowBinary)
		parsed.Records++

		if debug {
			slog.Debug("record written", "line", recordStartLine, "record_type", domain.Lossy(record.RecordType))
		}
	}

	describeOpenRecord := func() []byte {
		return fmt.Appendf(nil, "%s that started on line %d", domain.Lossy(record.RecordType), recordStartLine)
	}

	for !reader.eof {
		line := reader.readLineChunk(mainLineMax)
		lineNumber := reader.lineNumber + start.LinesBefore

		if isRecordStart(line) {
			// A record that is still open when the next one starts gets
			// written with what it has so far.
			if inRecord {
				write()
				parsed.Report.Skip(recordStartLine, domain.RecordCutShort, describeOpenRecord())
			}

			record = domain.Record{RecordType: firstWordOfLine(line)}
			recordStartLine = lineNumber
			recordNumber++
			parsed.Report.CurrentRecord = &domain.RecordRef{
				Number: recordNumber,
				Name:   domain.Lossy(record.RecordType),
			}
			inRecord = true
			skipping = false
			depth = 1

			continue
		}

		outsideAnyRecord := !inRecord && !skipping && depth <= 0

		if bytes.Contains(line, blockStart) {
			if skipping {
				depth++
				parsed.Report.Skip(lineNumber, domain.UnsupportedBlock, line)

				continue
			}

			// A block that is not loaded still counts as a record, so the
			// numbers stay the same as the ones the binary reader gives.
			if depth == 0 && isUnsupportedBlock(line) {
				skipping = true
				recordNumber++
				parsed.Report.CurrentRecord = &domain.RecordRef{
					Number: recordNumber,
					Name:   domain.Lossy(firstWordOfLine(line)),
				}
			}

			depth++
		}

		if bytes.Contains(line, blockEnd) {
			depth--

			if depth == 0 {
				if !skipping {
					write()
					record = domain.Record{}
				}

				inRecord = false
				skipping = false
				parsed.Report.CurrentRecord = nil
			}
		}

		if skipping {
			parsed.Report.Skip(lineNumber, domain.UnsupportedBlock, line)

			continue
		}

		outcome, field := applyLineToRecord(&record, line, reader, filename)

		if outsideAnyRecord {
			if len(trimWhitespace(line)) > 0 {
				parsed.Report.Skip(lineNumber, domain.OutsideRecord, line)
			}

			continue
		}

		switch outcome {
		case readButNoColumn:
			parsed.Report.CountFieldNotLoaded(field)
		case emptyValue:
			parsed.Report.Skip(lineNumber, domain.EmptyValue, line)
		case missingValue:
			parsed.Report.Skip(lineNumber, domain.MissingValue, line)
		case unknownLine:
			parsed.Report.CountUnknownLine(line)
		}
	}

	if inRecord {
		parsed.Report.Skip(recordStartLine, domain.RecordNeverClosed, describeOpenRecord())
	}

	endedBetweenRecords := !inRecord && !skipping && depth == 0

	return parsed, endedBetweenRecords
}
