package binary

import "math"

type fillerStripper struct {
	input        []byte
	pos          int
	out          []byte
	current      byte
	inRecord     bool
	lengthKnown  bool
	longLength   bool
	lengthOctets int32
	remaining    int32
}

func (s *fillerStripper) readMore() {
	if s.pos < len(s.input) {
		s.current = s.input[s.pos]
		s.pos++
	}
}

func (s *fillerStripper) copyCurrent() {
	s.out = append(s.out, s.current)
}

func (s *fillerStripper) startRecord() {
	s.copyCurrent()

	if s.current == 0xBF {
		s.readMore()
		s.copyCurrent()
	}

	s.inRecord = true
	s.lengthKnown = false
	s.longLength = false
}

func (s *fillerStripper) readLongLength() {
	firstDone := false

	s.lengthKnown = true

	for s.lengthOctets != 0 {
		if firstDone {
			s.readMore()
		}

		value := int32(s.current)

		if s.lengthOctets == 1 {
			s.remaining += value
		} else {
			firstDone = true
			s.remaining += powerOf16AsInt(s.lengthOctets) * value
		}

		s.copyCurrent()
		s.lengthOctets--
	}
}

func (s *fillerStripper) readHeaderByte() {
	if s.current == 0xFF {
		if !s.inRecord {
			return
		}

		if s.longLength {
			s.readLongLength()
		} else {
			s.copyCurrent()
		}

		return
	}

	switch {
	case !s.inRecord:
		s.startRecord()
	case s.current >= 129 && !s.longLength:
		s.lengthOctets = int32(s.current) - 128
		s.longLength = true
		s.copyCurrent()
	case s.longLength:
		s.readLongLength()
	default:
		s.lengthKnown = true
		s.remaining = int32(s.current)
		s.copyCurrent()
	}
}

func (s *fillerStripper) readBodyByte() {
	if s.remaining != 0 {
		s.remaining--
		s.copyCurrent()

		return
	}

	s.lengthKnown = false
	s.longLength = false

	if s.current == 0xFF {
		s.inRecord = false
	} else {
		s.startRecord()
	}
}

// Gives 16 to the given power the way C turns that into an int.
func powerOf16AsInt(power int32) int32 {
	value := math.Pow(16, float64(power))

	if value > math.MaxInt32 {
		return math.MinInt32
	}

	return int32(value)
}

// The odd cases here are on purpose, because the loaded tables were filled
// from files cleaned this way. Two examples: a tag that starts with 0xBF is
// assumed to be two bytes long, and a length of three or more bytes is
// worked out with the wrong multiplier.
func StripFiller(input []byte) []byte {
	s := fillerStripper{input: input, out: make([]byte, 0, len(input))}

	for s.pos < len(s.input) {
		s.current = s.input[s.pos]
		s.pos++

		if s.lengthKnown {
			s.readBodyByte()
		} else {
			s.readHeaderByte()
		}
	}

	return s.out
}
