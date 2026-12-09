// The text written here is what the text parser reads. It follows how asn1c
// prints a value: four spaces per level, lists and blocks in braces,
// bytes as spaced hex, and a choice shown as its picked value only.
package binary

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"cdr_parser_go/internal/shared/ber"
)

const (
	indent              = "    "
	hexDigits           = "0123456789ABCDEF"
	hexBytesPerLine     = 16
	octetStringTag      = 4
	bitStringTag        = 3
	textStringTag       = 22
	bytesShownInANote   = 64
	deepestSplitOfBytes = 16
)

type DecodedBinary struct {
	Text         []byte
	Notes        []string
	Records      int
	RecordEnds   []int
	StoppedEarly bool
}

type OnBadRecord int

const (
	KeepGoing OnBadRecord = iota
	Stop
)

type textWriter struct {
	text  []byte
	notes []string

	// A strict writer gives up on the whole file when a record holds
	// something its layout does not allow, and nothing from that record
	// on is printed. In normal use the writer is not strict: it notes
	// what it could not place, with the bytes, and carries on.
	strict bool
}

func LooksBinary(input []byte) bool {
	return len(input) > 0 && input[0] >= 0x80
}

func hexForNote(bytes []byte) string {
	if len(bytes) == 0 {
		return "it is empty"
	}

	shown := bytes[:min(len(bytes), bytesShownInANote)]

	var hex strings.Builder

	hex.WriteString("its bytes: ")

	for index, b := range shown {
		if index > 0 {
			hex.WriteByte(' ')
		}

		hex.WriteByte(hexDigits[b>>4])
		hex.WriteByte(hexDigits[b&0x0F])
	}

	if leftOut := len(bytes) - len(shown); leftOut > 0 {
		fmt.Fprintf(&hex, " and %d more", leftOut)
	}

	return hex.String()
}

func hasTag(f *field, t *ber.Value) bool {
	return f.class == t.Class && f.number == t.Number
}

func findField(fields []field, t *ber.Value) *field {
	for index := range fields {
		if hasTag(&fields[index], t) {
			return &fields[index]
		}
	}

	return nil
}

func holdsOtherValues(k kindType) bool {
	return k == blockKind || k == listOfKind || k == oneOfKind
}

func (w *textWriter) newLine(level int) {
	w.text = append(w.text, '\n')

	for range level {
		w.text = append(w.text, indent...)
	}
}

func (w *textWriter) problem(message string) error {
	if w.strict {
		return errors.New(message)
	}

	w.notes = append(w.notes, message)

	return nil
}

func (w *textWriter) writeInteger(name string, bytes []byte) error {
	// Leading bytes that only repeat the sign carry no value.
	for len(bytes) >= 2 {
		first, second := bytes[0], bytes[1]
		repeatsSign := (first == 0x00 && second < 0x80) || (first == 0xFF && second >= 0x80)

		if !repeatsSign {
			break
		}

		bytes = bytes[1:]
	}

	if len(bytes) > 8 {
		if err := w.problem(name + " is a number too big to hold"); err != nil {
			return err
		}

		for index, b := range bytes {
			if index > 0 {
				w.text = append(w.text, ':')
			}

			w.writeHexByte(b)
		}

		return nil
	}

	var value uint64

	if len(bytes) > 0 && bytes[0]&0x80 != 0 {
		value = math.MaxUint64
	}

	for _, b := range bytes {
		value = value<<8 | uint64(b)
	}

	w.text = strconv.AppendInt(w.text, int64(value), 10)

	return nil
}

func (w *textWriter) writeHexByte(b byte) {
	w.text = append(w.text, hexDigits[b>>4], hexDigits[b&0x0F])
}

func (w *textWriter) writeHex(bytes []byte, level int) {
	wraps := len(bytes) > hexBytesPerLine

	for index, b := range bytes {
		if index%hexBytesPerLine == 0 && wraps {
			w.newLine(level)
		} else if index > 0 {
			w.text = append(w.text, ' ')
		}

		w.writeHexByte(b)

		lineEndsHere := wraps && (index+1)%hexBytesPerLine == 0

		if lineEndsHere && index+1 < len(bytes) {
			w.text = append(w.text, ' ')
		}
	}
}

// The shift that clears the unused bits of the last byte is not range
// checked on purpose, so a count above 7 clears the whole byte.
func (w *textWriter) writeBits(bytes []byte, level int) {
	if len(bytes) == 0 {
		return
	}

	unusedBits := bytes[0]
	bits := append([]byte(nil), bytes[1:]...)

	if len(bits) > 0 {
		bits[len(bits)-1] &= byte(uint32(0xFF) << (uint32(unusedBits) & 31))
	}

	w.writeHex(bits, level)
}

func (w *textWriter) joinPieces(name string, pieceTag uint32, content []byte, depth uint32) ([]byte, error) {
	var joined []byte

	pos := 0

	for pos < len(content) {
		piece, err := ber.Read(content, pos)
		readable := err == nil && piece.Class == ber.Universal && piece.Number == pieceTag &&
			depth < deepestSplitOfBytes

		if !readable {
			if err := w.problem(name + " is split into parts that cannot be read"); err != nil {
				return nil, err
			}

			break
		}

		pos = piece.Next

		switch {
		case piece.Constructed:
			inner, err := w.joinPieces(name, pieceTag, piece.Content, depth+1)
			if err != nil {
				return nil, err
			}

			joined = append(joined, inner...)
		case pieceTag == bitStringTag:
			// Each piece of a bit string starts with its own count of
			// unused bits. Only the count of the last piece is kept.
			var unused byte
			var bits []byte

			if len(piece.Content) > 0 {
				unused, bits = piece.Content[0], piece.Content[1:]
			}

			if len(joined) == 0 {
				joined = append(joined, unused)
			} else {
				joined[0] = unused
			}

			joined = append(joined, bits...)
		default:
			joined = append(joined, piece.Content...)
		}
	}

	return joined, nil
}

func (w *textWriter) readParts(parent string, content []byte) ([]ber.Value, error) {
	var parts []ber.Value

	pos := 0

	for pos < len(content) {
		part, err := ber.Read(content, pos)
		if err != nil {
			problem := w.problem(parent + " could not be read to the end: " + err.Error())
			if problem != nil {
				return nil, problem
			}

			break
		}

		pos = part.Next
		parts = append(parts, part)
	}

	return parts, nil
}

func (w *textWriter) sortIntoMembers(name string, order order, fields []field, parts []ber.Value) ([]int, error) {
	found := make([]int, len(fields))

	for index := range found {
		found[index] = -1
	}

	inOrder := w.strict && order == asListed
	nextAllowed := 0

	for place := range parts {
		part := &parts[place]
		index := -1
		searchFrom := 0

		if inOrder {
			searchFrom = nextAllowed
		}

		for i := searchFrom; i < len(fields); i++ {
			if hasTag(&fields[i], part) {
				index = i

				break
			}
		}

		if index < 0 {
			err := w.problem(fmt.Sprintf(
				"field with tag %s inside %s is not in the layout or is out of place, %s",
				part.TagName(), name, hexForNote(part.Content),
			))
			if err != nil {
				return nil, err
			}

			continue
		}

		if inOrder {
			for i := nextAllowed; i < index; i++ {
				if fields[i].required {
					return nil, errors.New(name + " has no " + fields[i].name)
				}
			}

			nextAllowed = index + 1
		}

		if found[index] >= 0 {
			if err := w.problem(name + " holds " + fields[index].name + " twice"); err != nil {
				return nil, err
			}
		}

		found[index] = place
	}

	if w.strict {
		for index := range fields {
			if fields[index].required && found[index] < 0 {
				return nil, errors.New(name + " has no " + fields[index].name)
			}
		}
	}

	return found, nil
}

func (w *textWriter) writeBlock(name string, order order, fields []field, content []byte, level int) error {
	parts, err := w.readParts(name, content)
	if err != nil {
		return err
	}

	found, err := w.sortIntoMembers(name, order, fields, parts)
	if err != nil {
		return err
	}

	w.text = append(w.text, name...)
	w.text = append(w.text, " ::= {"...)

	for index, place := range found {
		if place < 0 {
			continue
		}

		w.newLine(level)
		w.text = append(w.text, fields[index].name...)
		w.text = append(w.text, ": "...)

		if err := w.writeValue(&fields[index], &parts[place], level+1); err != nil {
			return err
		}
	}

	w.newLine(level - 1)
	w.text = append(w.text, '}')

	return nil
}

func (w *textWriter) writeList(name string, items []field, content []byte, level int) error {
	parts, err := w.readParts(name, content)
	if err != nil {
		return err
	}

	w.text = append(w.text, name...)
	w.text = append(w.text, " ::= {"...)

	for place := range parts {
		part := &parts[place]

		if item := findField(items, part); item != nil {
			w.newLine(level)

			if err := w.writeValue(item, part, level+1); err != nil {
				return err
			}

			continue
		}

		err := w.problem(fmt.Sprintf(
			"item with tag %s inside %s is not in the layout, %s",
			part.TagName(), name, hexForNote(part.Content),
		))
		if err != nil {
			return err
		}
	}

	w.newLine(level - 1)
	w.text = append(w.text, '}')

	return nil
}

func (w *textWriter) writeChoice(name string, choices []field, content []byte, level int) error {
	var choice *field

	inner, err := ber.Read(content, 0)
	if err == nil {
		choice = findField(choices, &inner)
	}

	if choice == nil {
		err := w.problem(name + " holds a choice that is not in the layout, " + hexForNote(content))
		if err != nil {
			return err
		}

		w.text = append(w.text, "<absent>"...)

		return nil
	}

	if inner.Next != len(content) {
		if err := w.problem(name + " holds more than its one choice"); err != nil {
			return err
		}
	}

	return w.writeValue(choice, &inner, level)
}

func (w *textWriter) writeValue(f *field, t *ber.Value, level int) error {
	kindType := f.kind.kindType
	mustHoldValues := holdsOtherValues(kindType)
	isByteString := kindType == hexKind || kindType == textKind || kindType == bitsKind
	// The form of the tag that wraps a choice is not checked, only the
	// form of the choice inside it.
	isWrappedChoice := kindType == oneOfKind
	content := t.Content

	if w.strict && t.Constructed && isByteString {
		pieceTag := uint32(octetStringTag)

		switch kindType {
		case bitsKind:
			pieceTag = bitStringTag
		case textKind:
			pieceTag = textStringTag
		}

		joined, err := w.joinPieces(f.name, pieceTag, t.Content, 0)
		if err != nil {
			return err
		}

		content = joined
	} else if w.strict && t.Constructed != mustHoldValues && !isWrappedChoice {
		return errors.New(f.name + " has the wrong form for its type")
	}

	switch kindType {
	case integerKind:
		return w.writeInteger(f.name, content)
	case hexKind:
		w.writeHex(content, level)
	case bitsKind:
		w.writeBits(content, level)
	case textKind:
		w.text = append(w.text, content...)
	case booleanKind:
		isTrue := false

		for _, b := range content {
			if b != 0 {
				isTrue = true

				break
			}
		}

		if isTrue {
			w.text = append(w.text, "TRUE"...)
		} else {
			w.text = append(w.text, "FALSE"...)
		}
	case nullKind:
		w.text = append(w.text, "<present>"...)
	case blockKind:
		return w.writeBlock(f.kind.name, f.kind.order, f.kind.fields, content, level)
	case listOfKind:
		name := f.kind.name

		if name == "" {
			name = f.name
		}

		return w.writeList(name, f.kind.fields, content, level)
	case oneOfKind:
		return w.writeChoice(f.name, f.kind.fields, content, level)
	}

	return nil
}

func nameOfRecordNotLoaded(t *ber.Value) (string, bool) {
	if t.Class != ber.Context {
		return "", false
	}

	for _, record := range recordsNotLoaded {
		if record.number == t.Number {
			return record.name, true
		}
	}

	return "", false
}

func recordTypeNumber(record *ber.Value) (int64, bool) {
	pos := 0

	for {
		part, err := ber.Read(record.Content, pos)
		if err != nil {
			return 0, false
		}

		if part.Class == ber.Context && part.Number == 0 {
			var total int64

			for _, b := range part.Content {
				if total > math.MaxInt64/256 {
					return 0, false
				}

				total *= 256

				if total > math.MaxInt64-int64(b) {
					return 0, false
				}

				total += int64(b)
			}

			return total, true
		}

		pos = part.Next
	}
}

// The voice and the data files number their record kinds separately, and
// tags 20 and 21 are used by both. A data record there says so in its record
// type, 18 for SGSNPDPRecord and 19 for GGSNPDPRecord. A file holds one kind
// only, so the first record decides for the whole file.
func isDataFile(data []byte) bool {
	first, err := ber.Read(data, 0)
	if err != nil {
		return false
	}

	knownToVoice := findField(csRecords, &first) != nil
	recordType, ok := recordTypeNumber(&first)
	saysData := ok && (recordType == 18 || recordType == 19)

	return !knownToVoice || saysData
}

func DecodeBinaryToText(input []byte, onBadRecord OnBadRecord) DecodedBinary {
	data := StripFiller(input)
	writer := textWriter{}
	isData := isDataFile(data)
	keepGoing := isData || onBadRecord == KeepGoing
	layouts := csRecords

	if isData {
		layouts = loadedRecords
	}

	records := 0
	stoppedEarly := false
	pos := 0

	var recordEnds []int

	stopped := func(reason string) string {
		return fmt.Sprintf(
			"reading stopped at byte %d of %d (counted after the filler is removed): %s",
			pos, len(data), reason,
		)
	}

	for pos < len(data) {
		value, err := ber.Read(data, pos)
		if err != nil {
			writer.notes = append(writer.notes, stopped(err.Error()))
			stoppedEarly = true

			break
		}

		if record := findField(layouts, &value); record != nil {
			startOfRecord := len(writer.text)
			notesBefore := len(writer.notes)

			writer.strict = !keepGoing

			if err := writer.writeValue(record, &value, 1); err != nil {
				writer.text = writer.text[:startOfRecord]
				writer.notes = append(writer.notes, stopped(err.Error()))
				stoppedEarly = true

				break
			}

			writer.text = append(writer.text, '\n')
			recordEnds = append(recordEnds, len(writer.text))
			records++

			for index := notesBefore; index < len(writer.notes); index++ {
				writer.notes[index] = fmt.Sprintf("record %d at byte %d: %s", records, pos, writer.notes[index])
			}
		} else if name, ok := nameOfRecordNotLoaded(&value); ok && isData {
			writer.notes = append(writer.notes, fmt.Sprintf(
				"%s (tag %s) at byte %d is not loaded, %d bytes skipped",
				name, value.TagName(), pos, value.Next-pos,
			))
		} else if keepGoing {
			writer.notes = append(writer.notes, fmt.Sprintf(
				"tag %s at byte %d is not a known record type, %d bytes skipped, %s",
				value.TagName(), pos, value.Next-pos, hexForNote(value.Content),
			))
		} else {
			writer.notes = append(writer.notes, stopped("tag "+value.TagName()+" is not a known record type"))
			stoppedEarly = true

			break
		}

		pos = value.Next
	}

	return DecodedBinary{
		Text:         writer.text,
		Notes:        writer.notes,
		Records:      records,
		RecordEnds:   recordEnds,
		StoppedEarly: stoppedEarly,
	}
}
