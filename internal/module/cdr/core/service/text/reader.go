package text

import "bytes"

const (
	mainLineMax = 158
	nextLineMax = 78
)

type lineReader struct {
	data        []byte
	pos         int
	eof         bool
	lineNumber  int
	atLineStart bool
}

func newLineReader(data []byte) *lineReader {
	return &lineReader{data: data, atLineStart: true}
}

// A long line comes back in pieces, and the end of file only shows up on
// the read after the last newline. The rows already loaded were cut this
// way, so it must stay.
func (reader *lineReader) readLineChunk(max int) []byte {
	start := reader.pos

	if reader.atLineStart && reader.pos < len(reader.data) {
		reader.lineNumber++
	}

	for reader.pos-start < max {
		if reader.pos >= len(reader.data) {
			reader.eof = true

			break
		}

		char := reader.data[reader.pos]
		reader.pos++

		if char == '\n' {
			break
		}
	}

	line := reader.data[start:reader.pos]

	reader.atLineStart = len(line) > 0 && line[len(line)-1] == '\n'

	if nul := bytes.IndexByte(line, 0); nul >= 0 {
		return line[:nul]
	}

	return line
}
