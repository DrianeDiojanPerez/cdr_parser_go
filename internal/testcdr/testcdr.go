// Package testcdr builds binary CDR files for the tests, byte by byte from
// the tag tables in chapter 3.3 of the ZXUN CG document. It shares no code
// with the decoder, so a mistake in the decoder's layout shows up as a
// failing test.
package testcdr

import (
	"bytes"
	"encoding/hex"
	"strings"
)

const (
	imsi   = "07 62 59 10 70 50 52 F5"
	msisdn = "91 05 61 70 25 55"
	entity = "91 05 61 17 00 10"
)

var filler = bytes.Repeat([]byte{0xFF}, 37)

// Data gives an SGSN, an SGW and three PGW records with filler between them.
func Data() []byte {
	return join(filler, sgsn(), filler, sgw(), pgw(), []byte{0xFF}, pgwShort(), pgwRoaming(), filler)
}

// BinaryEdge gives records that hit the odd corners of the layout, ending
// with one that is cut short.
func BinaryEdge() []byte {
	ggsn := tlv("B5", tlv("80", "13"), tlv("83", imsi))
	whole := pgw()
	cutShort := whole[:len(whole)-9]

	return join(ggsn, filler, pgwFull(), sgsnCamel(), []byte{0xFF, 0xFF}, cutShort)
}

// Voice gives voice and SMS records in the layout of the Huawei switch.
func Voice() []byte {
	return join(filler, moCall(), []byte{0xFF, 0xFF}, mtSMS(), moCall(), filler)
}

// VoiceStops gives three records where the second holds a field the layout
// does not know. Strict reading stops there, so the third is not printed in
// that mode.
func VoiceStops() []byte {
	unknownField := tlv("A0", moCall()[3:], tlv("9F8A00", "01"))

	return join(mtSMS(), unknownField, mtSMS())
}

func sgsn() []byte {
	return tlv("B4",
		// Members are out of order on purpose. The decoder must print them in
		// the order the document defines them.
		tlv("9B", msisdn),
		tlv("80", "12"),
		tlv("83", imsi),
		tlv("84", "53 97 03 60 72 32 73 F0"),
		tlv("A5", tlv("80", "0A 14 1E 28")),
		tlv("88", "00 65"),
		tlv("89", "2E E1"),
		tlv("8A", "07 5B CD 15"),
		tlv("AB", tlv("80", "C0 A8 01 02")),
		tlv("8C", []byte("internet")),
		tlv("AE", tlv("A0", tlv("80", "0A 00 00 07"))),
		tlv("AF", tlv("30", tlv("83", "04 00"), tlv("84", "03 20 00"), tlv("85", "02"))),
		tlv("90", "21 08 11 09 00 00 2D 06 00"),
		tlv("91", "02 58"),
		tlv("93", "00"),
		tlv("98", "00 00 03"),
		tlv("9A", []byte("mnc069.mcc702.gprs")),
	)
}

func sgw() []byte {
	return tlv("BF4E",
		tlv("80", "54"),
		tlv("83", imsi),
		tlv("A4", tlv("80", "AC 10 00 01")),
		tlv("85", "0F 12 06"),
		tlv("A6", tlv("80", "AC 10 00 09")),
		tlv("87", []byte("lte.internet")),
		tlv("A9", tlv("A0", tlv("80", "0A 01 02 03"))),
		tlv("8D", "21 08 11 10 00 00 2D 06 00"),
		tlv("8E", "07 08"),
		tlv("8F", "10"),
		tlv("94", "00 00 04"),
		tlv("96", msisdn),
		tlv("9B", "07 F2 96"),
		tlv("9D", "53 97 03 60 72 32 73 10"),
		tlv("9F20", "18 07 F2 96 00 01 07 F2 96 00 00 01 01"),
		tlv("BF24", tlv("80", "AC 10 00 0A")),
		tlv("9F28", "2A"),
		tlv("BF64", tlv("A0", tlv("80", "FD 00 00 01"))),
	)
}

func pgw() []byte {
	return tlv("BF4F",
		tlv("80", "55"),
		tlv("83", "13 00 14 10 32 54 76 F8"),
		tlv("A4", tlv("80", "AC 10 00 0A")),
		tlv("85", "37"),
		tlv("A6", tlv("80", "C6 33 64 01")),
		tlv("87", []byte("internet")),
		tlv("A9", tlv("A0", tlv("80", "0A 02 03 04"))),
		tlv("8D", "21 08 12 10 00 00 2D 06 00"),
		tlv("8E", "3C"),
		tlv("8F", "00"),
		tlv("94", "00 00 05"),
		tlv("96", "91 41 51 55 21 43 F5"),
		tlv("BF22", tlv("30", tlv("81", "64"), tlv("8C", "10 00"), tlv("8D", "20 00"))),
		tlv("9B", "13 00 14"),
		tlv("9F25", "07 F2 96"),
		tlv("9F26", "21 08 12 10 00 01 2D 06 00"),
		tlv("9F27", "21 08 12 10 01 01 2D 06 00"),
		tlv("9F29", "07"),
	)
}

func pgwShort() []byte {
	return tlv("BF4F",
		tlv("83", imsi),
		tlv("A4", tlv("80", "AC 10 00 0A")),
		tlv("96", msisdn),
		tlv("9F25", "33 04 90"),
		tlv("8E", "09"),
	)
}

func pgwRoaming() []byte {
	return tlv("BF4F",
		tlv("83", imsi),
		tlv("96", msisdn),
		tlv("9B", "62 F2 10"),
		tlv("9F25", "07 F2 96"),
		tlv("9F20", "18 62 F2 10 00 01 62 F2 10 00 00 01 01"),
		tlv("8E", "03"),
	)
}

func pgwFull() []byte {
	return tlv("BF4F",
		tlv("80", "55"),
		tlv("83", imsi),
		// IPv6 gateway address.
		tlv("A4", tlv("81", "20 01 0D B8 00 00 00 00 00 00 00 00 00 00 00 01")),
		// Four bytes with the top bit set.
		tlv("85", "FF FF FF FE"),
		// Two serving nodes, the second given as text.
		tlv("A6", tlv("80", "C6 33 64 01"), tlv("82", []byte("198.51.100.2"))),
		tlv("87", []byte("internet")),
		// IPv6 address with a prefix length.
		tlv("A9", tlv("A0", tlv("A4",
			tlv("81", "20 01 0D B8 00 01 00 02 00 00 00 00 00 00 00 00"),
			tlv("82", "40"),
		))),
		tlv("8B", "FF"),
		// Two traffic volume entries.
		tlv("AC",
			tlv("30",
				tlv("A2", tlv("A2", tlv("81", "09"), tlv("86", "0F"))),
				tlv("83", "01 00"),
				tlv("84", "02 00"),
				tlv("85", "00"),
				tlv("86", "21 08 12 10 00 30 2D 06 00"),
				tlv("88", "18 07 F2 96 00 01 07 F2 96 00 00 01 01"),
			),
			tlv("30", tlv("83", "03 00"), tlv("84", "04 00"), tlv("85", "02")),
		),
		tlv("8D", "21 08 12 10 00 00 2D 06 00"),
		tlv("8E", "00 FF"),
		tlv("8F", "11"),
		tlv("B0", tlv("80", "24")),
		tlv("B1", tlv("30", tlv("A0", tlv("80", "AC 10 00 0A")), tlv("A1", tlv("02", "01"), tlv("02", "02")))),
		tlv("92", []byte("pgw01")),
		tlv("94", "00 00 06"),
		tlv("95", "00"),
		tlv("96", msisdn),
		tlv("97", "08 00"),
		tlv("98", "00"),
		tlv("99"),
		// Twenty bytes, so the hex wraps onto its own lines.
		tlv("9A", "00 01 02 03 04 05 06 07 08 09 0A 0B 0C 0D 0E 0F 10 11 12 13"),
		tlv("9B", "07 F2 96"),
		tlv("9D", "53 97 03 60 72 32 73 10"),
		tlv("9E", "06"),
		tlv("9F1F", "8A 00"),
		tlv("9F20", "18 07 F2 96 00 01 07 F2 96 00 00 01 01"),
		// Two service data entries, the first with a location of its own.
		tlv("BF22",
			tlv("30",
				tlv("81", "64"),
				tlv("82", []byte("rule-a")),
				tlv("84", "01"),
				tlv("85", "21 08 12 10 00 01 2D 06 00"),
				tlv("87", "1E"),
				tlv("88", "00 00 00 20"),
				tlv("A9", tlv("A2", tlv("81", "09"))),
				tlv("AA", tlv("80", "C6 33 64 01")),
				tlv("8C", "10 00"),
				tlv("8D", "20 00"),
				tlv("90", "00"),
				tlv("B3", tlv("30", tlv("81", "AB CD"))),
				tlv("94", "18 62 F2 10 00 01 62 F2 10 00 00 01 01"),
			),
			tlv("30", tlv("81", "00 C8"), tlv("8C", "30 00"), tlv("8D", "40 00")),
		),
		tlv("BF23", tlv("0A", "02"), tlv("0A", "00")),
		tlv("BF24", tlv("81", "01"), tlv("82", "31 32 33")),
		tlv("9F25", "07 F2 96"),
		tlv("9F26", "21 08 12 10 00 01 2D 06 00"),
		tlv("9F27", "21 08 12 10 01 01 2D 06 00"),
		tlv("9F29", "07"),
		tlv("BF2E", tlv("80", "77 69 66 69"), tlv("81", "00 11 22 33 44 55")),
		tlv("BF37", tlv("81", "09"), tlv("82", "03 E8")),
		tlv("9F65", "01"),
		tlv("9F66", []byte("pgw01;1234;5678")),
		tlv("BF67", tlv("81", "12 34")),
		tlv("BF69", tlv("80", "00 00 00 01"), tlv("81", "00"), tlv("82")),
		tlv("BF6A", tlv("81", "AA BB"), tlv("82", "FF")),
		// A tag the document does not define.
		tlv("9F7F", "01 02"),
	)
}

func sgsnCamel() []byte {
	return tlv("B4",
		tlv("80", "12"),
		tlv("83", imsi),
		tlv("91", "0A"),
		tlv("98", "00 00 07"),
		tlv("9B", msisdn),
		tlv("BE",
			tlv("81", "91 05 61 00 00 00"),
			tlv("82", "00 00 00 2A"),
			tlv("83", "00"),
			tlv("87", "06 40"),
		),
		tlv("B5", tlv("30", tlv("A0", tlv("80", "0A 14 1E 28")), tlv("A1", tlv("02", "09")))),
		tlv("9F24", "07 F2 96"),
	)
}

func moCall() []byte {
	return tlv("A0",
		tlv("80", "00"),
		tlv("81", imsi),
		tlv("82", "53 97 03 60 72 32 73 F0"),
		tlv("83", msisdn),
		tlv("84", "81 66 10 00 F9"),
		tlv("88", entity),
		tlv("AB", tlv("80", "07 F2 96 00 72 FF FF 28 DD"), tlv("A1", tlv("80", "07 F2 96"), tlv("81", "01"))),
		tlv("AD", tlv("83", "11")),
		tlv("93", "4F 18 90"),
		tlv("95", "21 08 11 09 00 00 2D 06 00"),
		tlv("96", "21 08 11 09 00 05 2D 06 00"),
		tlv("97", "21 08 11 09 01 05 2D 06 00"),
		tlv("98", "3C"),
		tlv("9D", "00"),
		tlv("9F1F", "03 80 0E 75"),
		tlv("9F35", "05 C0"),
		tlv("9F3F", []byte("MSC01")),
		tlv("9F42", "00 01"),
	)
}

func mtSMS() []byte {
	return tlv("A7",
		tlv("80", "07"),
		tlv("81", "91 05 61 00 00 F1"),
		tlv("82", imsi),
		tlv("84", msisdn),
		tlv("86", entity),
		tlv("88", "21 08 11 09 02 00 2D 06 00"),
		tlv("8C", []byte("MSC01")),
		tlv("8D", "00 02"),
		tlv("8E", "91 05 61 22 33 44"),
	)
}

// tlv builds one value. Each part is either hex text or raw bytes.
func tlv(tag string, parts ...any) []byte {
	var content []byte

	for _, part := range parts {
		switch p := part.(type) {
		case string:
			content = append(content, fromHex(p)...)
		case []byte:
			content = append(content, p...)
		}
	}

	size := len(content)
	out := fromHex(tag)

	switch {
	case size < 128:
		out = append(out, byte(size))
	case size < 256:
		out = append(out, 0x81, byte(size))
	default:
		out = append(out, 0x82, byte(size>>8), byte(size))
	}

	return append(out, content...)
}

func fromHex(text string) []byte {
	b, err := hex.DecodeString(strings.ReplaceAll(text, " ", ""))
	if err != nil {
		panic(err)
	}

	return b
}

func join(parts ...[]byte) []byte {
	return bytes.Join(parts, nil)
}
