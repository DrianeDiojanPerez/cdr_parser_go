package binary

import (
	"errors"
	"strconv"
)

const (
	universal uint8 = 0
	context   uint8 = 2
)

var (
	errCutShort      = errors.New("the data ends before the value does")
	errTagTooLong    = errors.New("the tag is longer than this reader supports")
	errLengthTooLong = errors.New("the length is longer than this reader supports")
	errNoEndMarker   = errors.New("an open-ended value has no end marker")
)

type tlv struct {
	class       uint8
	number      uint32
	constructed bool
	content     []byte
	next        int
}

func (t *tlv) tagName() string {
	class := "private"

	switch t.class {
	case universal:
		class = "universal"
	case 1:
		class = "application"
	case context:
		class = "context"
	}

	return class + " " + strconv.FormatUint(uint64(t.number), 10)
}

func readTag(data []byte, pos int) (class uint8, constructed bool, number uint32, next int, err error) {
	if pos >= len(data) {
		return 0, false, 0, 0, errCutShort
	}

	first := data[pos]
	class = first >> 6
	constructed = first&0x20 != 0
	pos++

	if first&0x1F != 0x1F {
		return class, constructed, uint32(first & 0x1F), pos, nil
	}

	for {
		if pos >= len(data) {
			return 0, false, 0, 0, errCutShort
		}

		b := data[pos]

		if number > (^uint32(0) >> 7) {
			return 0, false, 0, 0, errTagTooLong
		}

		number = (number << 7) | uint32(b&0x7F)
		pos++

		if b&0x80 == 0 {
			return class, constructed, number, pos, nil
		}
	}
}

func findEndMarker(data []byte, pos int, depth uint32) (int, error) {
	if depth > 64 {
		return 0, errNoEndMarker
	}

	for {
		if pos+2 > len(data) {
			return 0, errNoEndMarker
		}

		if data[pos] == 0 && data[pos+1] == 0 {
			return pos, nil
		}

		inner, err := readTLVAtDepth(data, pos, depth+1)
		if err != nil {
			return 0, err
		}

		pos = inner.next
	}
}

func readTLVAtDepth(data []byte, pos int, depth uint32) (tlv, error) {
	class, constructed, number, pos, err := readTag(data, pos)
	if err != nil {
		return tlv{}, err
	}

	if pos >= len(data) {
		return tlv{}, errCutShort
	}

	first := data[pos]
	start := pos + 1

	if first == 0x80 && constructed {
		end, err := findEndMarker(data, start, depth)
		if err != nil {
			return tlv{}, err
		}

		return tlv{class, number, constructed, data[start:end], end + 2}, nil
	}

	length := uint64(first)

	// A length of 0x80 on a plain value has no length bytes after it, and
	// is read as a length of zero.
	if first&0x80 != 0 {
		octets := int(first & 0x7F)

		if octets > len(data)-start {
			return tlv{}, errCutShort
		}

		length = 0

		for _, b := range data[start : start+octets] {
			if length>>(64-9) != 0 {
				return tlv{}, errLengthTooLong
			}

			length = (length << 8) | uint64(b)
		}

		start += octets
	}

	if length > uint64(len(data)-start) {
		return tlv{}, errCutShort
	}

	end := start + int(length)

	return tlv{class, number, constructed, data[start:end], end}, nil
}

func readTLV(data []byte, pos int) (tlv, error) {
	return readTLVAtDepth(data, pos, 0)
}
