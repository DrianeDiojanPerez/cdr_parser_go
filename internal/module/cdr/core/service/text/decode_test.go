package text

import "testing"

func TestDecoders(t *testing.T) {
	cases := []struct {
		name string
		got  []byte
		want string
	}{
		{"swapped digits", decodeSwappedDigits([]byte("07 62 59 10 70 50 52 F5")), "702695010705255"},
		{"swapped digits with filler inside", decodeSwappedDigits([]byte("07 F2 96")), "702-69"},
		{"local phone number", decodeLocalPhoneNumber([]byte(" 91 05 61 70 25 55")), "6075255"},
		{"phone number", decodePhoneNumber([]byte(" 91 05 61 70 25 55")), "5016075255"},
		{"phone number that is too short", decodeLocalPhoneNumber([]byte(" 9")), ""},
		{"timestamp keeps six parts", formatTimestamp([]byte("16 09 08 11 57 33 2D 06 00")), "2016-09-08 11:57:33"},
		{"hex to decimal", hexToDecimal([]byte("04 00 1A 5A")), "67115610"},
		{"hex to decimal wraps at 32 bits", hexToDecimal([]byte("FF FF FF FF")), "-1"},
		{"hex to decimal of nothing", hexToDecimal(nil), "0"},
		{"ipv4", hexToIPv4([]byte("0A 14 1E 28")), "10.20.30.40"},
		{"ipv4 with bytes missing", hexToIPv4([]byte("0A")), "10.0.0.0"},
		{"cell id", cellIDFromLocationArea([]byte("702-6900102EE1")), "12001"},
		{"cell id of a short area", cellIDFromLocationArea([]byte("70")), "0"},
		{"marker becomes a dash", replaceMarkerWithDash([]byte("000107F29600000101"), []byte("07F296")), "0001-00000101"},
	}

	for _, c := range cases {
		if string(c.got) != c.want {
			t.Errorf("%s = %q, want %q", c.name, c.got, c.want)
		}
	}
}
