package text

import (
	"bytes"
	"strconv"
)

const whitespace = " \t\n\v\f\r"

func trimWhitespace(value []byte) []byte {
	return bytes.Trim(value, whitespace)
}

func skipFirstBytes(value []byte, count int) []byte {
	if count > len(value) {
		return nil
	}

	return value[count:]
}

func removeSpaces(value []byte) []byte {
	out := make([]byte, 0, len(value))

	for _, char := range value {
		if char != ' ' {
			out = append(out, char)
		}
	}

	return out
}

// The swap walks the text by index and its flags are not cleared on a space,
// so an odd group of digits shifts every pair after it. This is kept as is
// because the loaded rows depend on it.
func decodeSwappedDigits(value []byte) []byte {
	out := make([]byte, 0, len(value))
	inPair := false
	firstTaken := false

	for i, char := range value {
		switch {
		case char == ' ':
			inPair = false
		case !inPair && !firstTaken:
			firstTaken = true
			inPair = true

			if i+1 < len(value) {
				out = append(out, value[i+1])
			} else {
				out = append(out, 0)
			}
		default:
			firstTaken = false
			inPair = false
			out = append(out, value[i-1])
		}
	}

	if nul := bytes.IndexByte(out, 0); nul >= 0 {
		out = out[:nul]
	}

	for len(out) > 0 && (out[len(out)-1] == 'F' || out[len(out)-1] == 'f') {
		out = out[:len(out)-1]
	}

	for i, char := range out {
		if char == 'F' || char == 'f' {
			out[i] = '-'
		}
	}

	return out
}

func stripHomeCountryCode(number []byte) []byte {
	return bytes.TrimPrefix(number, []byte("501"))
}

func decodePhoneNumber(value []byte) []byte {
	return decodeSwappedDigits(trimWhitespace(skipFirstBytes(value, 3)))
}

func decodeLocalPhoneNumber(value []byte) []byte {
	return stripHomeCountryCode(decodePhoneNumber(value))
}

func formatTimestamp(value []byte) []byte {
	out := make([]byte, 0, len(value)+2)
	out = append(out, "20"...)
	part := 0

	for _, char := range value {
		if char == ' ' {
			part++

			switch part {
			case 1, 2:
				out = append(out, '-')
			case 3:
				out = append(out, ' ')
			case 4, 5:
				out = append(out, ':')
			}
		} else if part < 6 {
			out = append(out, char)
		}
	}

	return out
}

func formatTrimmedTimestamp(value []byte) []byte {
	return trimWhitespace(formatTimestamp(trimWhitespace(value)))
}

// A character that is not a hex digit still adds its low four bits, and the
// total wraps at 32 bits. The loaded tables hold numbers worked out this way.
func hexToDecimal(value []byte) []byte {
	var total int32

	for _, char := range value {
		digit := char

		switch {
		case char == ' ':
			continue
		case char >= '0' && char <= '9':
			digit = char - '0'
		case char >= 'a' && char <= 'f':
			digit = char - 'a' + 10
		case char >= 'A' && char <= 'F':
			digit = char - 'A' + 10
		}

		total = total<<4 | int32(digit&0x0f)
	}

	return strconv.AppendInt(nil, int64(total), 10)
}

func hexToIPv4(value []byte) []byte {
	hex := removeSpaces(value)

	var out []byte

	for octet := range 4 {
		if octet > 0 {
			out = append(out, '.')
		}

		start := min(octet*2, len(hex))
		end := min(start+2, len(hex))

		out = append(out, hexToDecimal(hex[start:end])...)
	}

	return out
}

func cellIDFromLocationArea(locationArea []byte) []byte {
	if len(locationArea) < 4 {
		return []byte("0")
	}

	return hexToDecimal(locationArea[len(locationArea)-4:])
}

func replaceMarkerWithDash(value, marker []byte) []byte {
	out := bytes.Clone(value)

	for {
		at := bytes.Index(out, marker)
		if at < 0 || len(marker) == 0 {
			return out
		}

		out = append(out[:at], append([]byte("-"), out[at+len(marker):]...)...)
	}
}
