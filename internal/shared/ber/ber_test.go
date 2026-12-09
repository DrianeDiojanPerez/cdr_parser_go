package ber

import (
	"bytes"
	"testing"
)

func TestShortAndLongTagsAreRead(t *testing.T) {
	short, err := Read([]byte{0x83, 0x02, 0xAA, 0xBB, 0x00}, 0)
	if err != nil {
		t.Fatal(err)
	}

	if short.Class != Context || short.Number != 3 {
		t.Errorf("short tag is %s", short.TagName())
	}

	if !bytes.Equal(short.Content, []byte{0xAA, 0xBB}) || short.Next != 4 {
		t.Errorf("short value is % X, next %d", short.Content, short.Next)
	}

	long, err := Read([]byte{0xBF, 0x4F, 0x81, 0x01, 0x07}, 0)
	if err != nil {
		t.Fatal(err)
	}

	if long.Class != Context || long.Number != 79 {
		t.Errorf("long tag is %s", long.TagName())
	}

	if !bytes.Equal(long.Content, []byte{0x07}) {
		t.Errorf("long value is % X", long.Content)
	}

	threeByteTag, err := Read([]byte{0xBF, 0x81, 0x48, 0x00}, 0)
	if err != nil {
		t.Fatal(err)
	}

	if threeByteTag.Number != 200 {
		t.Errorf("three byte tag is %d", threeByteTag.Number)
	}
}

func TestOpenEndedValuesStopAtTheirEndMarker(t *testing.T) {
	data := []byte{0xB4, 0x80, 0x80, 0x01, 0x12, 0x00, 0x00, 0x99}

	value, err := Read(data, 0)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(value.Content, []byte{0x80, 0x01, 0x12}) || value.Next != 7 {
		t.Errorf("value is % X, next %d", value.Content, value.Next)
	}
}

func TestBrokenDataGivesAnError(t *testing.T) {
	cases := []struct {
		data []byte
		want error
	}{
		{[]byte{0x83, 0x05, 0x01}, ErrCutShort},
		{[]byte{0x83}, ErrCutShort},
		{[]byte{0x83, 0x89, 1, 1, 1, 1, 1, 1, 1, 1, 1}, ErrLengthTooLong},
	}

	for _, c := range cases {
		if _, err := Read(c.data, 0); err != c.want {
			t.Errorf("% X gave %v, want %v", c.data, err, c.want)
		}
	}
}
