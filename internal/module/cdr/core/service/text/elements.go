package text

import (
	"bytes"

	"cdr_parser_go/internal/module/cdr/core/domain"
)

type apply func(record *domain.Record, value []byte)

type element struct {
	key             string
	label           []byte
	valueOnNextLine bool
	apply           apply
}

func onSameLine(key string, apply apply) element {
	return element{key: key, label: []byte(key + ":"), apply: apply}
}

func onFollowingLine(key string, apply apply) element {
	return element{key: key, valueOnNextLine: true, apply: apply}
}

// The first key found anywhere in the line wins, so the order below decides
// which field a line feeds when one name sits inside another. It must not be
// sorted or turned into a lookup by exact name.
var elements = []element{
	onSameLine("recordType", func(*domain.Record, []byte) {}),
	onSameLine("servedIMSI", func(r *domain.Record, v []byte) {
		r.IMSI = decodeSwappedDigits(trimWhitespace(v))
	}),
	onSameLine("servedIMEISV", func(r *domain.Record, v []byte) {
		r.IMEI = decodeSwappedDigits(trimWhitespace(v))
	}),
	onSameLine("servedIMEI", func(r *domain.Record, v []byte) {
		r.IMEI = decodeSwappedDigits(trimWhitespace(v))
	}),
	onSameLine("servedMSISDN", func(r *domain.Record, v []byte) {
		r.ServedMSISDN = decodeLocalPhoneNumber(v)
	}),
	onSameLine("originationNumber", func(r *domain.Record, v []byte) {
		r.OriginationNumber = decodeLocalPhoneNumber(v)
	}),
	onSameLine("deliveryTime", func(r *domain.Record, v []byte) {
		r.AnswerTime = formatTimestamp(trimWhitespace(v))
		r.RecordOpeningTime = r.AnswerTime
	}),
	onSameLine("chargingID", func(r *domain.Record, v []byte) {
		r.ChargingID = removeSpaces(trimWhitespace(v))
	}),
	onSameLine("pDNConnectionID", func(r *domain.Record, v []byte) {
		r.PdnConnectionID = removeSpaces(trimWhitespace(v))
	}),
	onSameLine("dataVolumeGPRSDownlink", func(r *domain.Record, v []byte) {
		r.DataVolumeDownlink = removeSpaces(trimWhitespace(v))
	}),
	onSameLine("datavolumeFBCDownlink", func(r *domain.Record, v []byte) {
		r.DataVolumeDownlink = removeSpaces(trimWhitespace(v))
	}),
	onSameLine("dataVolumeGPRSUplink", func(r *domain.Record, v []byte) {
		r.DataVolumeUplink = removeSpaces(trimWhitespace(v))
	}),
	onSameLine("datavolumeFBCUplink", func(r *domain.Record, v []byte) {
		r.DataVolumeUplink = removeSpaces(trimWhitespace(v))
	}),
	onSameLine("ratingGroup", func(r *domain.Record, v []byte) {
		r.ServiceCentre = removeSpaces(trimWhitespace(v))
	}),
	onSameLine("accessPointNameNI", func(r *domain.Record, v []byte) {
		r.AccessPointNameNI = removeSpaces(trimWhitespace(v))
	}),
	onSameLine("accessPointNameOI", func(r *domain.Record, v []byte) {
		r.AccessPointNameOI = removeSpaces(trimWhitespace(v))
	}),
	onSameLine("originationTime", func(r *domain.Record, v []byte) {
		r.OriginationTime = formatTrimmedTimestamp(v)
		r.AnswerTime = r.OriginationTime
		r.RecordOpeningTime = r.OriginationTime
	}),
	onSameLine("recordOpeningTime", func(r *domain.Record, v []byte) {
		r.RecordOpeningTime = formatTrimmedTimestamp(v)
	}),
	onSameLine("interrogationTime", func(r *domain.Record, v []byte) {
		r.RecordOpeningTime = formatTrimmedTimestamp(v)
	}),
	onSameLine("startTime", func(r *domain.Record, v []byte) {
		r.RecordOpeningTime = formatTrimmedTimestamp(v)
		r.AnswerTime = r.RecordOpeningTime
	}),
	onSameLine("seizureTime", func(r *domain.Record, v []byte) {
		r.SeizureTime = formatTrimmedTimestamp(v)
	}),
	onSameLine("recordingEntity", func(r *domain.Record, v []byte) {
		r.RecordingEntity = decodeLocalPhoneNumber(v)
	}),
	onSameLine("callReference", func(r *domain.Record, v []byte) {
		r.CallReference = hexToDecimal(trimWhitespace(v))
	}),
	onFollowingLine("sgsnAddressList: sgsnAddressList", func(r *domain.Record, v []byte) {
		r.SgsnAddress = hexToIPv4(trimWhitespace(v))
	}),
	onFollowingLine("s-GWAddress: s-GWAddress", func(r *domain.Record, v []byte) {
		r.SgwAddress = hexToIPv4(trimWhitespace(v))
	}),
	onFollowingLine("servingNodeAddress: servingNodeAddress", func(r *domain.Record, v []byte) {
		r.SgsnAddress = hexToIPv4(trimWhitespace(v))
	}),
	onSameLine("ggsnAddressUsed", func(r *domain.Record, v []byte) {
		r.GgsnAddress = hexToIPv4(trimWhitespace(v))
	}),
	onSameLine("p-GWAddressUsed", func(r *domain.Record, v []byte) {
		r.PgwAddress = hexToIPv4(trimWhitespace(v))
	}),
	onSameLine("p-GWAddress", func(r *domain.Record, v []byte) {
		r.PgwAddress = hexToIPv4(trimWhitespace(v))
	}),
	onSameLine("servedPDPPDNAddressExt", func(r *domain.Record, v []byte) {
		r.ServedPdpPdnAddressExt = hexToIPv4(trimWhitespace(v))
	}),
	onSameLine("servedPDPPDNAddress", func(r *domain.Record, v []byte) {
		r.ServedPdpPdnAddress = hexToIPv4(trimWhitespace(v))
	}),
	onSameLine("servedPDPAddress", func(r *domain.Record, v []byte) {
		r.ServedPdpAddress = hexToIPv4(trimWhitespace(v))
	}),
	onSameLine("smsResult", func(r *domain.Record, v []byte) {
		r.CauseOfClosing = trimWhitespace(v)
	}),
	onSameLine("causeForRecClosing", func(r *domain.Record, v []byte) {
		r.CauseForRecClosing = trimWhitespace(v)
	}),
	onSameLine("locationAreaCode", func(*domain.Record, []byte) {}),
	onSameLine("locationArea", func(r *domain.Record, v []byte) {
		r.LocationArea = decodeSwappedDigits(trimWhitespace(v))
		r.CellID = cellIDFromLocationArea(r.LocationArea)
	}),
	onSameLine("userLocationInformation", func(r *domain.Record, v []byte) {
		area := removeSpaces(trimWhitespace(v))
		r.LocationArea = replaceMarkerWithDash(skipFirstBytes(area, 8), []byte("07F296"))
	}),
	onSameLine("cellIdentifier", func(r *domain.Record, v []byte) {
		r.CellID = hexToDecimal(trimWhitespace(v))
	}),
	onSameLine("plmnId", func(r *domain.Record, v []byte) {
		r.PlmnID = decodeSwappedDigits(trimWhitespace(v))
	}),
	onSameLine("servingNodePLMNIdentifier", func(r *domain.Record, v []byte) {
		plmn, partner := lookupPlmnAndPartner(decodeSwappedDigits(trimWhitespace(v)))
		setIfPresent(&r.ServingNodePlmn, plmn)
		setIfPresent(&r.RoamingPartnerID, partner)
	}),
	onSameLine("p-GWPLMNIdentifier", func(r *domain.Record, v []byte) {
		plmn, partner := lookupPlmnAndPartner(decodeSwappedDigits(trimWhitespace(v)))
		setIfPresent(&r.PgwPlmn, plmn)
		setIfPresent(&r.PgwRoamingPartnerID, partner)
	}),
	onSameLine("duration", func(r *domain.Record, v []byte) {
		r.Duration = trimWhitespace(v)
	}),
	onSameLine("callDuration", func(r *domain.Record, v []byte) {
		r.Duration = trimWhitespace(v)
	}),
	onSameLine("answerTime", func(r *domain.Record, v []byte) {
		r.AnswerTime = formatTimestamp(trimWhitespace(v))
		r.RecordOpeningTime = r.AnswerTime
	}),
	onSameLine("releaseTime", func(r *domain.Record, v []byte) {
		r.ReleaseTime = formatTrimmedTimestamp(v)
	}),
	onSameLine("endTime", func(r *domain.Record, v []byte) {
		r.ReleaseTime = formatTrimmedTimestamp(v)
	}),
	onSameLine("stopTime", func(r *domain.Record, v []byte) {
		r.ReleaseTime = formatTrimmedTimestamp(v)
	}),
	onSameLine("mscIncomingTKGP", func(r *domain.Record, v []byte) {
		r.MscIncomingTKGP = hexToDecimal(trimWhitespace(v))
	}),
	onSameLine("incomingTKGPName", func(r *domain.Record, v []byte) {
		r.IncomingTKGPName = v
	}),
	onSameLine("mscOutgoingTKGP", func(r *domain.Record, v []byte) {
		r.MscOutgoingTKGP = hexToDecimal(trimWhitespace(v))
	}),
	onSameLine("outgoingTKGPName", func(r *domain.Record, v []byte) {
		r.OutgoingTKGPName = v
	}),
	onSameLine("callingNumber", func(r *domain.Record, v []byte) {
		r.CallingNumber = decodeSwappedDigits(trimWhitespace(v))
	}),
	onSameLine("destinationNumber", func(r *domain.Record, v []byte) {
		r.DestinationNumber = decodeLocalPhoneNumber(v)
	}),
	onSameLine("calledNumber", func(r *domain.Record, v []byte) {
		r.CalledNumber = decodeLocalPhoneNumber(v)
	}),
	onSameLine("connectedNumber", func(r *domain.Record, v []byte) {
		r.ConnectedNumber = decodePhoneNumber(v)
	}),
	onSameLine("routingNumber", func(r *domain.Record, v []byte) {
		r.RoutingNumber = decodePhoneNumber(v)
	}),
	onSameLine("roamingNumber", func(r *domain.Record, v []byte) {
		r.RoamingNumber = decodePhoneNumber(v)
	}),
	onSameLine("serviceCentre", func(r *domain.Record, v []byte) {
		r.ServiceCentre = decodeLocalPhoneNumber(v)
	}),
	onSameLine("translatedNumber", func(r *domain.Record, v []byte) {
		r.DialledDigits = decodeLocalPhoneNumber(v)
	}),
	onSameLine("dialledNumber", func(r *domain.Record, v []byte) {
		r.DialledDigits = decodeLocalPhoneNumber(v)
	}),
	onSameLine("basicService", func(r *domain.Record, v []byte) {
		r.TeleServiceCode = trimWhitespace(v)
	}),
	onSameLine("recordSequenceNumber", func(r *domain.Record, v []byte) {
		r.RecordSequenceNo = hexToDecimal(trimWhitespace(v))
	}),
	onSameLine("serviceKey", func(r *domain.Record, v []byte) {
		r.ServiceKey = trimWhitespace(v)
	}),
	onSameLine("levelOfCAMELService", func(r *domain.Record, v []byte) {
		r.LevelOfCamelService = trimWhitespace(v)
	}),
	onSameLine("defaultCallHandling", func(r *domain.Record, v []byte) {
		r.DefaultCallHandling = trimWhitespace(v)
	}),
	onSameLine("isCAMELCall", func(r *domain.Record, v []byte) {
		r.IsCamelCall = trimWhitespace(v)
	}),
	onSameLine("ssCode", func(r *domain.Record, v []byte) {
		r.SsCode = trimWhitespace(v)
	}),
	onSameLine("callingPartyRoamingInd", func(r *domain.Record, v []byte) {
		r.CallingPartyRoamingInd = v
	}),
	onSameLine("calledPartyRoamingInd", func(r *domain.Record, v []byte) {
		r.CalledPartyRoamingInd = v
	}),
}

func setIfPresent(field *[]byte, value []byte) {
	if value != nil {
		*field = value
	}
}

func lookupPlmnAndPartner(code []byte) (plmn, partner []byte) {
	for _, known := range domain.KnownRoamingNetworks {
		if known.Code == string(code) {
			return []byte(known.Network), []byte(known.Country)
		}
	}

	var parts [][]byte

	for _, part := range bytes.Split(code, []byte("-")) {
		if len(part) > 0 {
			parts = append(parts, part)
		}
	}

	if len(parts) > 0 {
		partner = parts[0]
	}

	if len(parts) > 1 {
		plmn = parts[1]
	}

	return plmn, partner
}

type lineOutcome int

const (
	loaded lineOutcome = iota
	readButNoColumn
	emptyValue
	missingValue
	unknownLine
)

// These fields are matched so they cannot fall through to a shorter key,
// but nothing they hold ends up in the insert.
func hasNoColumn(key string) bool {
	return key == "recordType" || key == "locationAreaCode" || key == "basicService"
}

func applyLineToRecord(record *domain.Record, line []byte, reader *lineReader, filename []byte) (lineOutcome, string) {
	record.Filename = filename

	line = trimWhitespace(line)

	var found *element

	for i := range elements {
		if bytes.Contains(line, []byte(elements[i].key)) {
			found = &elements[i]

			break
		}
	}

	if found == nil {
		return unknownLine, ""
	}

	if found.valueOnNextLine {
		found.apply(record, reader.readLineChunk(nextLineMax))

		return loaded, found.key
	}

	// A key with no colon after it carries no value, so the line is skipped.
	at := bytes.Index(line, found.label)
	if at < 0 {
		return missingValue, found.key
	}

	value := line[at+len(found.label):]

	found.apply(record, value)

	switch {
	case hasNoColumn(found.key):
		return readButNoColumn, found.key
	case len(trimWhitespace(value)) == 0:
		return emptyValue, found.key
	default:
		return loaded, found.key
	}
}
