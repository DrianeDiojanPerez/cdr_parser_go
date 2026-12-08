package service

import (
	"bytes"
	"log/slog"
	"runtime"
	"sync"

	"cdr_parser_go/internal/module/cdr/core/domain"
	"cdr_parser_go/internal/module/cdr/core/service/binary"
	"cdr_parser_go/internal/module/cdr/core/service/text"
)

const recordsPerPiece = 256

type howToParse int

const (
	onAllCores howToParse = iota
	onOneCore
)

type piece struct {
	text  []byte
	start text.PieceStart
}

type pieceResult struct {
	parsed              domain.Parsed
	endedBetweenRecords bool
}

func parsePieces(pieces []piece, filename []byte, table string) []pieceResult {
	results := make([]pieceResult, len(pieces))
	next := make(chan int)

	var workers sync.WaitGroup

	for range min(runtime.GOMAXPROCS(0), len(pieces)) {
		workers.Go(func() {
			for index := range next {
				parsed, ended := text.ParsePiece(pieces[index].text, filename, table, pieces[index].start)
				results[index] = pieceResult{parsed: parsed, endedBetweenRecords: ended}
			}
		})
	}

	for index := range pieces {
		next <- index
	}

	close(next)
	workers.Wait()

	return results
}

// The records of a binary file do not depend on each other, so their text
// is cut into pieces at record ends and the pieces are parsed on all cores.
// The results are joined in file order, which keeps the output the same.
func parseDecodedText(decoded []byte, recordEnds []int, filename []byte, table string) (domain.Parsed, bool) {
	var ends []int

	for last := recordsPerPiece - 1; ; last += recordsPerPiece {
		if last >= len(recordEnds) {
			if len(recordEnds)%recordsPerPiece != 0 {
				ends = append(ends, recordEnds[len(recordEnds)-1])
			}

			break
		}

		ends = append(ends, recordEnds[last])
	}

	if len(ends) < 2 || ends[len(ends)-1] != len(decoded) {
		return domain.Parsed{}, false
	}

	pieces := make([]piece, 0, len(ends))
	start := text.PieceStart{}
	from := 0

	for index, to := range ends {
		pieces = append(pieces, piece{text: decoded[from:to], start: start})
		start.LinesBefore += bytes.Count(decoded[from:to], []byte("\n"))
		start.RecordsBefore = min((index+1)*recordsPerPiece, len(recordEnds))
		from = to
	}

	results := parsePieces(pieces, filename, table)

	sqlSize, rowsSize := 0, 0

	for _, result := range results {
		if !result.endedBetweenRecords {
			return domain.Parsed{}, false
		}

		sqlSize += len(result.parsed.SQL)
		rowsSize += len(result.parsed.RowBinary)
	}

	whole := domain.Parsed{
		SQL:       make([]byte, 0, sqlSize),
		RowBinary: make([]byte, 0, rowsSize),
	}

	for _, result := range results {
		whole.SQL = append(whole.SQL, result.parsed.SQL...)
		whole.RowBinary = append(whole.RowBinary, result.parsed.RowBinary...)
		whole.Records += result.parsed.Records
		whole.Report.Skipped = append(whole.Report.Skipped, result.parsed.Report.Skipped...)

		for name, count := range result.parsed.Report.FieldsNotLoaded {
			if whole.Report.FieldsNotLoaded == nil {
				whole.Report.FieldsNotLoaded = make(map[string]int)
			}

			whole.Report.FieldsNotLoaded[name] += count
		}
	}

	return whole, true
}

func parseCdrFileWith(input, filename []byte, table string, onBadRecord binary.OnBadRecord, how howToParse) domain.Parsed {
	if !binary.LooksBinary(input) {
		return text.ParseCdrText(input, filename, table)
	}

	decoded := binary.DecodeBinaryToText(input, onBadRecord)

	slog.Info("binary file decoded to text", "bytes", len(input), "records", decoded.Records)
	slog.Info("parsing started", "bytes", len(decoded.Text), "table", table)

	var parsed domain.Parsed

	inPieces := false

	if how == onAllCores {
		parsed, inPieces = parseDecodedText(decoded.Text, decoded.RecordEnds, filename, table)
	}

	if !inPieces {
		parsed, _ = text.ParsePiece(decoded.Text, filename, table, text.PieceStart{})
	}

	slog.Info("parsing finished", "records", parsed.Records, "problems", len(parsed.Report.Skipped))

	parsed.Report.AddBinaryNotes(decoded.Notes)
	parsed.Report.BinaryReadingStoppedEarly = decoded.StoppedEarly
	parsed.DecodedText = decoded.Text

	return parsed
}

func ParseCdrFile(input, filename []byte, table string) domain.Parsed {
	return parseCdrFileWith(input, filename, table, binary.KeepGoing, onAllCores)
}

// ParseCdrFileOnOneCore exists so the tests can check that parsing in
// pieces gives the same result as parsing the text in one go.
func ParseCdrFileOnOneCore(input, filename []byte, table string) domain.Parsed {
	return parseCdrFileWith(input, filename, table, binary.KeepGoing, onOneCore)
}

// ParseCdrFileStrict stops at the first voice record its layout refuses.
// It exists for the tests of the strict layout rules.
func ParseCdrFileStrict(input, filename []byte, table string) domain.Parsed {
	return parseCdrFileWith(input, filename, table, binary.Stop, onAllCores)
}
