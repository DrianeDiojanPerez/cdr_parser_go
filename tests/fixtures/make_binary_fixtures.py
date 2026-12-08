"""Writes the binary test files, byte by byte from the tag tables in chapter
3.3 of the ZXUN CG document. It shares no code with the Go decoder, so a
mistake in the decoder's layout shows up as a failing test.

Run with: python3 -I tests/fixtures/make_binary_fixtures.py
"""

from pathlib import Path

HERE = Path(__file__).parent


def tlv(tag, *parts):
    content = b"".join(bytes.fromhex(p) if isinstance(p, str) else p for p in parts)
    size = len(content)

    if size < 128:
        length = bytes([size])
    elif size < 256:
        length = bytes([0x81, size])
    else:
        length = bytes([0x82, size >> 8, size & 0xFF])

    return bytes.fromhex(tag) + length + content


def text(value):
    return value.encode("ascii")


IMSI = "07 62 59 10 70 50 52 F5"
MSISDN = "91 05 61 70 25 55"
FILLER = b"\xff" * 37

sgsn = tlv(
    "B4",
    # Members are out of order on purpose. The reader must print them in the
    # order the document defines them.
    tlv("9B", MSISDN),
    tlv("80", "12"),
    tlv("83", IMSI),
    tlv("84", "53 97 03 60 72 32 73 F0"),
    tlv("A5", tlv("80", "0A 14 1E 28")),
    tlv("88", "00 65"),
    tlv("89", "2E E1"),
    tlv("8A", "07 5B CD 15"),
    tlv("AB", tlv("80", "C0 A8 01 02")),
    tlv("8C", text("internet")),
    tlv("AE", tlv("A0", tlv("80", "0A 00 00 07"))),
    tlv("AF", tlv("30", tlv("83", "04 00"), tlv("84", "03 20 00"), tlv("85", "02"))),
    tlv("90", "21 08 11 09 00 00 2D 06 00"),
    tlv("91", "02 58"),
    tlv("93", "00"),
    tlv("98", "00 00 03"),
    tlv("9A", text("mnc069.mcc702.gprs")),
)

sgw = tlv(
    "BF4E",
    tlv("80", "54"),
    tlv("83", IMSI),
    tlv("A4", tlv("80", "AC 10 00 01")),
    tlv("85", "0F 12 06"),
    tlv("A6", tlv("80", "AC 10 00 09")),
    tlv("87", text("lte.internet")),
    tlv("A9", tlv("A0", tlv("80", "0A 01 02 03"))),
    tlv("8D", "21 08 11 10 00 00 2D 06 00"),
    tlv("8E", "07 08"),
    tlv("8F", "10"),
    tlv("94", "00 00 04"),
    tlv("96", MSISDN),
    tlv("9B", "07 F2 96"),
    tlv("9D", "53 97 03 60 72 32 73 10"),
    tlv("9F20", "18 07 F2 96 00 01 07 F2 96 00 00 01 01"),
    tlv("BF24", tlv("80", "AC 10 00 0A")),
    tlv("9F28", "2A"),
    tlv("BF64", tlv("A0", tlv("80", "FD 00 00 01"))),
)

pgw = tlv(
    "BF4F",
    tlv("80", "55"),
    tlv("83", "13 00 14 10 32 54 76 F8"),
    tlv("A4", tlv("80", "AC 10 00 0A")),
    tlv("85", "37"),
    tlv("A6", tlv("80", "C6 33 64 01")),
    tlv("87", text("internet")),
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

pgw_short = tlv(
    "BF4F",
    tlv("83", IMSI),
    tlv("A4", tlv("80", "AC 10 00 0A")),
    tlv("96", MSISDN),
    tlv("9F25", "33 04 90"),
    tlv("8E", "09"),
)

pgw_roaming = tlv(
    "BF4F",
    tlv("83", IMSI),
    tlv("96", MSISDN),
    tlv("9B", "62 F2 10"),
    tlv("9F25", "07 F2 96"),
    tlv("9F20", "18 62 F2 10 00 01 62 F2 10 00 00 01 01"),
    tlv("8E", "03"),
)

(HERE / "data.bin").write_bytes(
    FILLER + sgsn + FILLER + sgw + pgw + b"\xff" + pgw_short + pgw_roaming + FILLER
)

ggsn = tlv("B5", tlv("80", "13"), tlv("83", IMSI))

pgw_full = tlv(
    "BF4F",
    tlv("80", "55"),
    tlv("83", IMSI),
    # IPv6 gateway address.
    tlv("A4", tlv("81", "20 01 0D B8 00 00 00 00 00 00 00 00 00 00 00 01")),
    # Four bytes with the top bit set.
    tlv("85", "FF FF FF FE"),
    # Two serving nodes, the second given as text.
    tlv("A6", tlv("80", "C6 33 64 01"), tlv("82", text("198.51.100.2"))),
    tlv("87", text("internet")),
    # IPv6 address with a prefix length.
    tlv(
        "A9",
        tlv(
            "A0",
            tlv("A4", tlv("81", "20 01 0D B8 00 01 00 02 00 00 00 00 00 00 00 00"), tlv("82", "40")),
        ),
    ),
    tlv("8B", "FF"),
    # Two traffic volume entries.
    tlv(
        "AC",
        tlv(
            "30",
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
    tlv("92", text("pgw01")),
    tlv("94", "00 00 06"),
    tlv("95", "00"),
    tlv("96", MSISDN),
    tlv("97", "08 00"),
    tlv("98", "00"),
    tlv("99"),
    # Twenty bytes, so the hex wraps onto its own lines.
    tlv("9A", "00 01 02 03 04 05 06 07 08 09 0A 0B 0C 0D 0E 0F 10 11 12 13"),
    tlv("9B", "07 F2 96"),
    tlv("9D", "53 97 03 60 72 32 73 10"),
    tlv("9E", "06"),
    tlv("9F1F", "8A 00"),
    tlv("9F20", "18 07 F2 96 00 01 07 F2 96 00 00 01 01"),
    # Two service data entries, the first with a location of its own.
    tlv(
        "BF22",
        tlv(
            "30",
            tlv("81", "64"),
            tlv("82", text("rule-a")),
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
    tlv("9F66", text("pgw01;1234;5678")),
    tlv("BF67", tlv("81", "12 34")),
    tlv("BF69", tlv("80", "00 00 00 01"), tlv("81", "00"), tlv("82")),
    tlv("BF6A", tlv("81", "AA BB"), tlv("82", "FF")),
    # A tag the document does not define.
    tlv("9F7F", "01 02"),
)

sgsn_camel = tlv(
    "B4",
    tlv("80", "12"),
    tlv("83", IMSI),
    tlv("91", "0A"),
    tlv("98", "00 00 07"),
    tlv("9B", MSISDN),
    tlv(
        "BE",
        tlv("81", "91 05 61 00 00 00"),
        tlv("82", "00 00 00 2A"),
        tlv("83", "00"),
        tlv("87", "06 40"),
    ),
    tlv("B5", tlv("30", tlv("A0", tlv("80", "0A 14 1E 28")), tlv("A1", tlv("02", "09")))),
    tlv("9F24", "07 F2 96"),
)

cut_short = pgw[: len(pgw) - 9]

(HERE / "binary_edge.bin").write_bytes(
    ggsn + FILLER + pgw_full + sgsn_camel + b"\xff\xff" + cut_short
)

# Voice and SMS records, in the layout of the Huawei switch. The numbers are
# made up. The expected text is in the _decoded.txt files next to them.
ENTITY = "91 05 61 17 00 10"

mo_call = tlv(
    "A0",
    tlv("80", "00"),
    tlv("81", IMSI),
    tlv("82", "53 97 03 60 72 32 73 F0"),
    tlv("83", MSISDN),
    tlv("84", "81 66 10 00 F9"),
    tlv("88", ENTITY),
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
    tlv("9F3F", text("MSC01")),
    tlv("9F42", "00 01"),
)

mt_sms = tlv(
    "A7",
    tlv("80", "07"),
    tlv("81", "91 05 61 00 00 F1"),
    tlv("82", IMSI),
    tlv("84", MSISDN),
    tlv("86", ENTITY),
    tlv("88", "21 08 11 09 02 00 2D 06 00"),
    tlv("8C", text("MSC01")),
    tlv("8D", "00 02"),
    tlv("8E", "91 05 61 22 33 44"),
)

(HERE / "voice.bin").write_bytes(FILLER + mo_call + b"\xff\xff" + mt_sms + mo_call + FILLER)

# The second record holds a field the layout does not know. Strict reading
# stops there, so the third record is not printed in that mode.
unknown_field = tlv("A0", mo_call[3:], tlv("9F8A00", "01"))

(HERE / "voice_stops.bin").write_bytes(mt_sms + unknown_field + mt_sms)
