package domain

import (
	"encoding/binary"
	"errors"
)

var ErrRowBinaryIsCut = errors.New("the rows end in the middle of a value")

// The values point into rows and are not copied.
func ColumnsFromRowBinary(rows []byte) ([ColumnCount][][]byte, error) {
	var columns [ColumnCount][][]byte

	for len(rows) > 0 {
		for column := range columns {
			length, used := binary.Uvarint(rows)
			if used <= 0 || uint64(len(rows)-used) < length {
				return columns, ErrRowBinaryIsCut
			}

			end := used + int(length)

			columns[column] = append(columns[column], rows[used:end:end])
			rows = rows[end:]
		}
	}

	return columns, nil
}
