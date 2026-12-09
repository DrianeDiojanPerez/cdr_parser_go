package ber

import (
	"errors"
	"math"
	"strconv"
)

const (
	Universal   uint8 = 0
	Application uint8 = 1
	Context     uint8 = 2
)

const (
	constructedBit  = 0x20
	tagNumberBits   = 0x1F
	longTagMarker   = 0x1F
	moreBytesFollow = 0x80
	lowSevenBits    = 0x7F
	longLengthBit   = 0x80
	openEndedLength = 0x80
	endMarkerSize   = 2

	// A broken file can look like values nested without end, so the search
	// for an end marker gives up after this many levels.
	maxNesting = 64
)

var (
	ErrCutShort      = errors.New("the data ends before the value does")
	ErrTagTooLong    = errors.New("the tag is longer than this reader supports")
	ErrLengthTooLong = errors.New("the length is longer than this reader supports")
	ErrNoEndMarker   = errors.New("an open-ended value has no end marker")
)

type Value struct {
	Class       uint8
	Number      uint32
	Constructed bool
	Content     []byte

	// Next is where the value after this one starts.
	Next int
}

func (v *Value) TagName() string {
	class := "private"

	switch v.Class {
	case Universal:
		class = "universal"
	case Application:
		class = "application"
	case Context:
		class = "context"
	}

	return class + " " + strconv.FormatUint(uint64(v.Number), 10)
}

func Read(data []byte, pos int) (Value, error) {
	return readAtDepth(data, pos, 0)
}

func readAtDepth(data []byte, pos int, depth int) (Value, error) {
	class, constructed, number, pos, err := readTag(data, pos)
	if err != nil {
		return Value{}, err
	}

	if pos >= len(data) {
		return Value{}, ErrCutShort
	}

	if data[pos] == openEndedLength && constructed {
		start := pos + 1

		end, err := findEndMarker(data, start, depth)
		if err != nil {
			return Value{}, err
		}

		return Value{
			Class:       class,
			Number:      number,
			Constructed: constructed,
			Content:     data[start:end],
			Next:        end + endMarkerSize,
		}, nil
	}

	start, length, err := readLength(data, pos)
	if err != nil {
		return Value{}, err
	}

	end := start + length

	return Value{
		Class:       class,
		Number:      number,
		Constructed: constructed,
		Content:     data[start:end],
		Next:        end,
	}, nil
}

func readTag(data []byte, pos int) (class uint8, constructed bool, number uint32, next int, err error) {
	if pos >= len(data) {
		return 0, false, 0, 0, ErrCutShort
	}

	first := data[pos]
	class = first >> 6
	constructed = first&constructedBit != 0

	if first&tagNumberBits != longTagMarker {
		return class, constructed, uint32(first & tagNumberBits), pos + 1, nil
	}

	number, next, err = readLongTagNumber(data, pos+1)
	if err != nil {
		return 0, false, 0, 0, err
	}

	return class, constructed, number, next, nil
}

// Tag numbers above 30 follow the first byte, seven bits per byte, and
// every byte but the last has its high bit set.
func readLongTagNumber(data []byte, pos int) (number uint32, next int, err error) {
	for {
		if pos >= len(data) {
			return 0, 0, ErrCutShort
		}

		b := data[pos]

		if number > math.MaxUint32>>7 {
			return 0, 0, ErrTagTooLong
		}

		number = number<<7 | uint32(b&lowSevenBits)
		pos++

		if b&moreBytesFollow == 0 {
			return number, pos, nil
		}
	}
}

// A length under 128 fits in one byte. Anything bigger sets the high bit,
// and the low seven bits then say how many length bytes come after it.
func readLength(data []byte, pos int) (start int, length int, err error) {
	first := data[pos]
	start = pos + 1
	size := uint64(first)

	// A length of 0x80 on a plain value has no length bytes after it, and
	// is read as a length of zero.
	if first&longLengthBit != 0 {
		count := int(first & lowSevenBits)

		if count > len(data)-start {
			return 0, 0, ErrCutShort
		}

		size = 0

		for _, b := range data[start : start+count] {
			if size > math.MaxUint64>>9 {
				return 0, 0, ErrLengthTooLong
			}

			size = size<<8 | uint64(b)
		}

		start += count
	}

	if size > uint64(len(data)-start) {
		return 0, 0, ErrCutShort
	}

	return start, int(size), nil
}

// An open-ended value stops at two zero bytes. The values inside it can hold
// zero bytes too, so we step over each inner value whole and only look for
// the marker between them.
func findEndMarker(data []byte, pos int, depth int) (int, error) {
	if depth > maxNesting {
		return 0, ErrNoEndMarker
	}

	for {
		if pos+endMarkerSize > len(data) {
			return 0, ErrNoEndMarker
		}

		if data[pos] == 0 && data[pos+1] == 0 {
			return pos, nil
		}

		inner, err := readAtDepth(data, pos, depth+1)
		if err != nil {
			return 0, err
		}

		pos = inner.Next
	}
}
