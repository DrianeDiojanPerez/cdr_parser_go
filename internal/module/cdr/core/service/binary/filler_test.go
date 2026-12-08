package binary

import (
	"bytes"
	"testing"
)

func TestFillerBetweenRecordsIsRemoved(t *testing.T) {
	input := []byte{0xFF, 0xB4, 0x02, 0x80, 0x00, 0xFF, 0xFF, 0xBF, 0x4F, 0x01, 0xFF}
	want := []byte{0xB4, 0x02, 0x80, 0x00, 0xBF, 0x4F, 0x01, 0xFF}

	if got := StripFiller(input); !bytes.Equal(got, want) {
		t.Errorf("got % X, want % X", got, want)
	}
}

func TestTwoByteLengthIsFollowed(t *testing.T) {
	input := []byte{0xB4, 0x82, 0x01, 0x00}
	input = append(input, bytes.Repeat([]byte{0xFF}, 256)...)
	input = append(input, 0xFF, 0xFF, 0xB4, 0x00)

	want := append(bytes.Clone(input[:260]), 0xB4, 0x00)

	if got := StripFiller(input); !bytes.Equal(got, want) {
		t.Errorf("got % X, want % X", got, want)
	}
}
