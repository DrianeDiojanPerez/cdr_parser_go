package folderevents

import (
	"encoding/binary"
	"slices"
	"testing"

	"golang.org/x/sys/unix"
)

func TestEventsAreReadFromWhatLinuxWrites(t *testing.T) {
	one := func(mask uint32, name string, padding int) []byte {
		event := make([]byte, 16, 16+len(name)+padding)
		binary.NativeEndian.PutUint32(event[4:], mask)
		binary.NativeEndian.PutUint32(event[12:], uint32(len(name)+padding))

		return append(append(event, name...), make([]byte, padding)...)
	}

	data := append(one(unix.IN_CREATE, "a.dat", 3), one(unix.IN_CLOSE_WRITE, "b.dat", 11)...)
	// A last event that is cut off must not be read past its end.
	data = append(data, one(unix.IN_MODIFY, "c.dat", 3)[:20]...)

	got := eventsIn(data, "/in")
	want := []Event{
		{Path: "/in/a.dat", Mask: unix.IN_CREATE},
		{Path: "/in/b.dat", Mask: unix.IN_CLOSE_WRITE},
	}

	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
