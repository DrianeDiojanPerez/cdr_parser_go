package binary

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()

	content, err := os.ReadFile(filepath.Join("../../../../../../tests/fixtures", name))
	if err != nil {
		t.Fatal(err)
	}

	return content
}

// Each .bin file was put together by hand from the tag tables in the ZXUN CG
// document (see make_binary_fixtures.py). The _decoded.txt file next to it
// holds the text it must give.
func TestBinaryRecordsMatch(t *testing.T) {
	cases := []struct {
		name         string
		records      int
		recordEnds   []int
		stoppedEarly bool
	}{
		{"data", 5, []int{793, 1515, 2338, 2510, 2761}, false},
		{"binary_edge", 2, []int{3928, 4564}, true},
		{"voice", 3, []int{747, 1083, 1830}, false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			decoded := DecodeBinaryToText(fixture(t, c.name+".bin"), KeepGoing)
			want := fixture(t, c.name+"_decoded.txt")

			if !bytes.Equal(decoded.Text, want) {
				t.Errorf("text differs:\n%s\nwant:\n%s", decoded.Text, want)
			}

			if decoded.Records != c.records || !slices.Equal(decoded.RecordEnds, c.recordEnds) {
				t.Errorf("got %d records ending at %v", decoded.Records, decoded.RecordEnds)
			}

			if decoded.StoppedEarly != c.stoppedEarly {
				t.Errorf("stopped early is %t", decoded.StoppedEarly)
			}
		})
	}
}

func TestStrictModeStopsAtAnUnknownField(t *testing.T) {
	decoded := DecodeBinaryToText(fixture(t, "voice_stops.bin"), Stop)
	want := fixture(t, "voice_stops_decoded.txt")
	wantNotes := []string{
		"reading stopped at byte 69 of 289 (counted after the filler is removed): " +
			"field with tag context 1280 inside MOCallRecord is not in the layout " +
			"or is out of place, its bytes: 01",
	}

	if !bytes.Equal(decoded.Text, want) {
		t.Errorf("text differs:\n%s\nwant:\n%s", decoded.Text, want)
	}

	if decoded.Records != 1 || !slices.Equal(decoded.RecordEnds, []int{336}) {
		t.Errorf("got %d records ending at %v", decoded.Records, decoded.RecordEnds)
	}

	if !decoded.StoppedEarly || !slices.Equal(decoded.Notes, wantNotes) {
		t.Errorf("stopped early is %t, notes are %q", decoded.StoppedEarly, decoded.Notes)
	}
}

func TestAFileWithItsEndMissingIsMarkedAsCutShort(t *testing.T) {
	whole := fixture(t, "voice.bin")
	fromWhole := DecodeBinaryToText(whole, KeepGoing)
	fromCut := DecodeBinaryToText(whole[:len(whole)-40], KeepGoing)
	wantNotes := []string{
		"reading stopped at byte 215 of 358 (counted after the filler is removed): " +
			"the data ends before the value does",
	}

	if fromWhole.StoppedEarly || len(fromWhole.Notes) != 0 {
		t.Errorf("the whole file gave notes %q", fromWhole.Notes)
	}

	if !fromCut.StoppedEarly || !slices.Equal(fromCut.Notes, wantNotes) {
		t.Errorf("stopped early is %t, notes are %q", fromCut.StoppedEarly, fromCut.Notes)
	}

	if fromCut.Records != 2 || fromWhole.Records != 3 {
		t.Errorf("got %d records from the cut file and %d from the whole", fromCut.Records, fromWhole.Records)
	}
}

func TestUnknownFieldIsLoggedAndTheRestOfTheFileStillLoads(t *testing.T) {
	decoded := DecodeBinaryToText(fixture(t, "voice_stops.bin"), KeepGoing)
	wantNotes := []string{
		"record 2 at byte 69: field with tag context 1280 inside MOCallRecord is not in the " +
			"layout or is out of place, its bytes: 01",
	}

	if decoded.Records != 3 || !slices.Equal(decoded.RecordEnds, []int{336, 1083, 1419}) {
		t.Errorf("got %d records ending at %v", decoded.Records, decoded.RecordEnds)
	}

	if decoded.StoppedEarly || !slices.Equal(decoded.Notes, wantNotes) {
		t.Errorf("stopped early is %t, notes are %q", decoded.StoppedEarly, decoded.Notes)
	}
}

func TestBinaryProblemsAreNoted(t *testing.T) {
	wantNotes := []string{
		"GGSNPDPRecord (tag context 21) at byte 0 is not loaded, 15 bytes skipped",
		"record 1 at byte 15: field with tag context 127 inside PGWRecord is not in the " +
			"layout or is out of place, its bytes: 01 02",
		"reading stopped at byte 639 of 772 (counted after the filler is removed): " +
			"the data ends before the value does",
	}

	for _, onBadRecord := range []OnBadRecord{KeepGoing, Stop} {
		decoded := DecodeBinaryToText(fixture(t, "binary_edge.bin"), onBadRecord)

		if decoded.Records != 2 || !slices.Equal(decoded.Notes, wantNotes) {
			t.Errorf("got %d records, notes are %q", decoded.Records, decoded.Notes)
		}
	}
}

func TestTextInputIsNotTakenForBinary(t *testing.T) {
	if LooksBinary([]byte("MOCallRecord ::= {\n}\n")) || LooksBinary(nil) {
		t.Error("text or empty input was taken for binary")
	}

	if !LooksBinary(fixture(t, "voice.bin")) {
		t.Error("a binary file was not taken for binary")
	}
}

func nextRandom(seed *uint32) uint32 {
	*seed = *seed*1_103_515_245 + 12_345

	return *seed >> 16
}

func randomBytes(seed *uint32, favourites []byte) []byte {
	length := int(nextRandom(seed)) % 600
	out := make([]byte, 0, length)

	for range length {
		pick := int(nextRandom(seed))

		if pick%3 == 0 {
			out = append(out, favourites[pick/3%len(favourites)])
		} else {
			out = append(out, byte(pick))
		}
	}

	return out
}

func checkRecordEnds(t *testing.T, decoded DecodedBinary) {
	t.Helper()

	if decoded.Records != len(decoded.RecordEnds) {
		t.Fatalf("%d records but %d record ends", decoded.Records, len(decoded.RecordEnds))
	}

	for _, end := range decoded.RecordEnds {
		if end < 1 || end > len(decoded.Text) || decoded.Text[end-1] != '\n' {
			t.Fatalf("record end %d is not after a line break", end)
		}
	}
}

func TestRandomBinaryInputIsSurvived(t *testing.T) {
	favourites := []byte{0xFF, 0xBF, 0x4F, 0x4E, 0xB4, 0x30, 0x80, 0x81, 0x82, 0xA4, 0xAC, 0x00, 0x01}

	for _, start := range [][]byte{{0xBF, 0x4F}, {0xA0}, {0xA1}, {0xB4}} {
		seed := uint32(99)

		for range 3_000 {
			noise := append(bytes.Clone(start), randomBytes(&seed, favourites)...)

			checkRecordEnds(t, DecodeBinaryToText(noise, KeepGoing))
			checkRecordEnds(t, DecodeBinaryToText(noise, Stop))
		}
	}
}

func TestDamagedFilesAreSurvived(t *testing.T) {
	original := bytes.Repeat(fixture(t, "voice_stops.bin"), 200)
	seed := uint32(23)

	for round := range uint32(40) {
		input := bytes.Clone(original)

		for range 1 + round%5 {
			at := int(nextRandom(&seed)) * 7 % len(input)

			switch round % 3 {
			case 0:
				input[at] ^= 1 << (nextRandom(&seed) % 8)
			case 1:
				input[at] = byte(nextRandom(&seed))
			default:
				input = slices.Delete(input, at, at+1)
			}
		}

		checkRecordEnds(t, DecodeBinaryToText(input, KeepGoing))

		strict := DecodeBinaryToText(input, Stop)

		checkRecordEnds(t, strict)

		if strict.StoppedEarly && !strings.Contains(strings.Join(strict.Notes, "\n"), "reading stopped at byte") {
			t.Fatalf("round %d stopped early with notes %q", round, strict.Notes)
		}
	}
}

func TestEveryCutOfAFixtureIsSurvived(t *testing.T) {
	for _, name := range []string{"data.bin", "binary_edge.bin", "voice.bin", "voice_stops.bin"} {
		whole := fixture(t, name)

		for cut := range len(whole) {
			checkRecordEnds(t, DecodeBinaryToText(whole[:cut], KeepGoing))
			checkRecordEnds(t, DecodeBinaryToText(whole[:cut], Stop))
		}
	}
}
