package binary

import (
	"bytes"
	"testing"
)

func TestShortAndLongTagsAreRead(t *testing.T) {
	short, err := readTLV([]byte{0x83, 0x02, 0xAA, 0xBB, 0x00}, 0)
	if err != nil {
		t.Fatal(err)
	}

	if short.class != context || short.number != 3 {
		t.Errorf("short tag is %s", short.tagName())
	}

	if !bytes.Equal(short.content, []byte{0xAA, 0xBB}) || short.next != 4 {
		t.Errorf("short value is % X, next %d", short.content, short.next)
	}

	long, err := readTLV([]byte{0xBF, 0x4F, 0x81, 0x01, 0x07}, 0)
	if err != nil {
		t.Fatal(err)
	}

	if long.class != context || long.number != 79 {
		t.Errorf("long tag is %s", long.tagName())
	}

	if !bytes.Equal(long.content, []byte{0x07}) {
		t.Errorf("long value is % X", long.content)
	}

	threeByteTag, err := readTLV([]byte{0xBF, 0x81, 0x48, 0x00}, 0)
	if err != nil {
		t.Fatal(err)
	}

	if threeByteTag.number != 200 {
		t.Errorf("three byte tag is %d", threeByteTag.number)
	}
}

func TestOpenEndedValuesStopAtTheirEndMarker(t *testing.T) {
	data := []byte{0xB4, 0x80, 0x80, 0x01, 0x12, 0x00, 0x00, 0x99}

	value, err := readTLV(data, 0)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(value.content, []byte{0x80, 0x01, 0x12}) || value.next != 7 {
		t.Errorf("value is % X, next %d", value.content, value.next)
	}
}

func TestBrokenDataGivesAnError(t *testing.T) {
	cases := []struct {
		data []byte
		want error
	}{
		{[]byte{0x83, 0x05, 0x01}, errCutShort},
		{[]byte{0x83}, errCutShort},
		{[]byte{0x83, 0x89, 1, 1, 1, 1, 1, 1, 1, 1, 1}, errLengthTooLong},
	}

	for _, c := range cases {
		if _, err := readTLV(c.data, 0); err != c.want {
			t.Errorf("% X gave %v, want %v", c.data, err, c.want)
		}
	}
}
