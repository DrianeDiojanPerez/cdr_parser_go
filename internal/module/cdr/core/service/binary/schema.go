// The record layouts come from "ZXUN CG ASN.1 CDR Format Description (PS)"
// v6.7.4. Member order follows the definitions in its chapter 3.2 and the tag
// numbers follow the tag tables in chapter 3.3.

package binary

import "cdr_parser_go/internal/shared/ber"

type order uint8

const (
	anyOrder order = iota
	asListed
)

type kindType uint8

const (
	integerKind kindType = iota
	hexKind
	bitsKind
	textKind
	booleanKind
	nullKind
	blockKind
	listOfKind
	oneOfKind
)

type kind struct {
	kindType kindType
	name     string
	order    order
	fields   []field
}

type field struct {
	class    uint8
	number   uint32
	name     string
	kind     kind
	required bool
}

type recordName struct {
	number uint32
	name   string
}

var (
	kindInteger = kind{kindType: integerKind}
	kindHex     = kind{kindType: hexKind}
	kindBits    = kind{kindType: bitsKind}
	kindText    = kind{kindType: textKind}
	kindBoolean = kind{kindType: booleanKind}
	kindNull    = kind{kindType: nullKind}
)

func block(name string, order order, fields []field) kind {
	return kind{kindType: blockKind, name: name, order: order, fields: fields}
}

func listOf(name string, items []field) kind {
	return kind{kindType: listOfKind, name: name, fields: items}
}

func oneOf(choices []field) kind {
	return kind{kindType: oneOfKind, fields: choices}
}

func member(number uint32, name string, kind kind) field {
	return field{class: ber.Context, number: number, name: name, kind: kind}
}

func required(number uint32, name string, kind kind) field {
	return field{class: ber.Context, number: number, name: name, kind: kind, required: true}
}

func item(number uint32, kind kind) field {
	return field{class: ber.Universal, number: number, kind: kind}
}

const (
	sequenceTag   uint32 = 16
	integerTag    uint32 = 2
	enumeratedTag uint32 = 10
)

var ipAddress = []field{
	member(0, "iPBinV4Address", kindHex),
	member(1, "iPBinV6Address", kindHex),
	member(2, "iPTextV4Address", kindText),
	member(3, "iPTextV6Address", kindText),
}

var ipv6WithPrefix = []field{
	member(1, "iPBinV6Address", kindHex),
	member(2, "pDPAddressPrefixLength", kindInteger),
}

var ipAddressOrPrefix = []field{
	member(0, "iPBinV4Address", kindHex),
	member(1, "iPBinV6Address", kindHex),
	member(2, "iPTextV4Address", kindText),
	member(3, "iPTextV6Address", kindText),
	member(
		4,
		"iPBinV6AddressWithPrefix",
		block(
			"IPBinV6AddressWithPrefixLength",
			anyOrder,
			ipv6WithPrefix,
		),
	),
}

var pdpAddress = []field{
	member(0, "iPAddress", oneOf(ipAddressOrPrefix)),
	member(1, "eTSIAddress", kindHex),
}

var gsmQos = []field{
	member(0, "reliability", kindInteger),
	member(1, "delay", kindInteger),
	member(2, "precedence", kindInteger),
	member(3, "peakThroughput", kindInteger),
	member(4, "meanThroughput", kindInteger),
}

var epcQos = []field{
	member(1, "qCI", kindInteger),
	member(2, "maxRequestedBandwithUL", kindInteger),
	member(3, "maxRequestedBandwithDL", kindInteger),
	member(4, "guaranteedBitrateUL", kindInteger),
	member(5, "guaranteedBitrateDL", kindInteger),
	member(6, "aRP", kindInteger),
	member(7, "aPNAggregateMaxBitrateUL", kindInteger),
	member(8, "aPNAggregateMaxBitrateDL", kindInteger),
}

var qosInformation = []field{
	member(
		0,
		"gsmQosInformation",
		block("GSMQoSInformation", anyOrder, gsmQos),
	),
	member(1, "umtsQosInformation", kindHex),
	member(
		2,
		"ePCQoSInformation",
		block("EPCQoSInformation", anyOrder, epcQos),
	),
}

var changeOfCharCondition = []field{
	member(1, "qosRequested", oneOf(qosInformation)),
	member(2, "qosNegotiated", oneOf(qosInformation)),
	member(3, "dataVolumeGPRSUplink", kindInteger),
	member(4, "dataVolumeGPRSDownlink", kindInteger),
	member(5, "changeCondition", kindInteger),
	member(6, "changeTime", kindHex),
	member(7, "tariffLevel", kindInteger),
	member(8, "ePCUserLocationInformation", kindHex),
	member(
		9,
		"ePCQoSInformation",
		block("EPCQoSInformation", anyOrder, epcQos),
	),
}

var trafficVolumes = []field{item(
	sequenceTag,
	block(
		"ChangeOfCharCondition",
		anyOrder,
		changeOfCharCondition,
	),
)}

var afRecordInformation = []field{member(1, "aFChargingIdentifier", kindHex)}

var afRecords = []field{item(
	sequenceTag,
	block("AFRecordInformation", anyOrder, afRecordInformation),
)}

var changeOfServiceCondition = []field{
	member(1, "ratingGroup", kindInteger),
	member(2, "chargingRuleBaseName", kindText),
	member(3, "resultCode", kindInteger),
	member(4, "localSequenceNumber", kindInteger),
	member(5, "timeOfFirstUsage", kindHex),
	member(6, "timeOfLastUsage", kindHex),
	member(7, "timeUsage", kindInteger),
	member(8, "serviceConditionChange", kindHex),
	member(9, "qoSInformationNeg", oneOf(qosInformation)),
	member(10, "servingNodeAddress", oneOf(ipAddress)),
	member(12, "datavolumeFBCUplink", kindInteger),
	member(13, "datavolumeFBCDownlink", kindInteger),
	member(14, "timeOfReport", kindHex),
	member(16, "failureHandlingContinue", kindBoolean),
	member(17, "serviceIdentifier", kindInteger),
	member(19, "aFRecordInformation", listOf("", afRecords)),
	member(20, "userLocationInformation", kindHex),
	member(24, "eventCounter", kindInteger),
	member(25, "l7UpVolume", kindInteger),
	member(26, "l7DownVolume", kindInteger),
	member(27, "attemptCounter", kindInteger),
	member(28, "serviceChargeType", kindInteger),
	member(29, "threeGPP2UserLocationInformation", kindHex),
	member(30, "sponsorIdentity", kindHex),
	member(31, "applicationServiceProviderIdentity", kindHex),
}

var serviceData = []field{item(
	sequenceTag,
	block(
		"ChangeOfServiceCondition",
		anyOrder,
		changeOfServiceCondition,
	),
)}

var diagnostics = []field{
	member(0, "gsm0408Cause", kindInteger),
	member(1, "gsm0902MapErrorValue", kindInteger),
	member(2, "ccittQ767Cause", kindInteger),
	member(3, "networkSpecificCause", kindInteger),
	member(4, "manufacturerSpecificCause", kindInteger),
	member(5, "positionMethodFailureCause", kindInteger),
	member(6, "unauthorizedLCSClientCause", kindInteger),
}

var sequenceNumbers = []field{item(integerTag, kindInteger)}

var addressSequenceNumberList = []field{
	member(0, "gsnAddress", oneOf(ipAddress)),
	member(1, "sequenceNumberList", listOf("", sequenceNumbers)),
}

var addressSequenceNumberLists = []field{item(
	sequenceTag,
	block(
		"AddressSequenceNumberList",
		anyOrder,
		addressSequenceNumberList,
	),
)}

var camelInformationPdp = []field{
	member(1, "sCFAddress", kindHex),
	member(2, "serviceKey", kindHex),
	member(3, "defaultTransactionHandling", kindInteger),
	member(4, "cAMELAccessPointNameNI", kindText),
	member(5, "cAMELAccessPointNameOI", kindText),
	member(6, "numberOfDPEncountered", kindInteger),
	member(7, "levelOfCAMELService", kindBits),
	member(8, "freeFormatData", kindHex),
	member(9, "fFDAppendIndicator", kindBoolean),
}

var servingNodeTypes = []field{item(enumeratedTag, kindInteger)}

var subscriptionID = []field{
	member(1, "subscriptionIDType", kindInteger),
	member(2, "subscriptionIDData", kindHex),
}

var twanUserLocation = []field{member(0, "sSID", kindHex), member(1, "bSSID", kindHex)}

var userCsgInformation = []field{
	member(0, "cSGId", kindHex),
	member(1, "cSGAccessMode", kindInteger),
	member(2, "cSGMembershipIndication", kindNull),
}

var psFurnishChargingInformation = []field{
	member(1, "pSFreeFormatData", kindHex),
	member(2, "pSFFDAppendIndicator", kindBoolean),
}

var sgsnPdpRecord = []field{
	member(0, "recordType", kindInteger),
	member(1, "networkInitiation", kindBoolean),
	member(3, "servedIMSI", kindHex),
	member(4, "servedIMEI", kindHex),
	member(5, "sgsnAddressList", listOf("", ipAddress)),
	member(6, "msNetworkCapability", kindHex),
	member(7, "routingArea", kindHex),
	member(8, "locationAreaCode", kindHex),
	member(9, "cellIdentifier", kindHex),
	member(10, "chargingID", kindInteger),
	member(11, "ggsnAddressUsed", oneOf(ipAddress)),
	member(12, "accessPointNameNI", kindText),
	member(13, "pdpType", kindHex),
	member(14, "servedPDPAddress", oneOf(pdpAddress)),
	member(
		15,
		"listOfTrafficVolumes",
		listOf("", trafficVolumes),
	),
	member(16, "recordOpeningTime", kindHex),
	member(17, "duration", kindInteger),
	member(18, "sgsnChange", kindBoolean),
	member(19, "causeForRecClosing", kindInteger),
	member(20, "diagnostics", oneOf(diagnostics)),
	member(
		21,
		"listOfRecordSequenceNumber",
		listOf("", addressSequenceNumberLists),
	),
	member(22, "nodeID", kindText),
	member(23, "recordExtensions", kindInteger),
	member(24, "localSequenceNumber", kindHex),
	member(25, "apnSelectionMode", kindInteger),
	member(26, "accessPointNameOI", kindText),
	member(27, "servedMSISDN", kindHex),
	member(28, "chargingCharacteristics", kindHex),
	member(29, "systemType", kindInteger),
	member(
		30,
		"cAMELInformationPDP",
		block("CAMELInformationPDP", anyOrder, camelInformationPdp),
	),
	member(31, "rNCUnsentDownlinkVolume", kindInteger),
	member(32, "consolidationResult", kindInteger),
	member(
		33,
		"chgLocalSeqNoList",
		listOf("", addressSequenceNumberLists),
	),
	member(34, "chChSelectionMode", kindInteger),
	member(35, "dynamicAddressFlag", kindBoolean),
	member(36, "cellPLMNID", kindHex),
	member(37, "servedPDPPDNAddressExt", oneOf(pdpAddress)),
}

var sgwRecord = []field{
	member(0, "recordType", kindInteger),
	member(3, "servedIMSI", kindHex),
	member(4, "s-GWAddress", listOf("", ipAddress)),
	member(5, "chargingID", kindInteger),
	member(6, "servingNodeAddress", listOf("", ipAddress)),
	member(7, "accessPointNameNI", kindText),
	member(8, "pdpPDNType", kindHex),
	member(9, "servedPDPPDNAddress", oneOf(pdpAddress)),
	member(11, "dynamicAddressFlag", kindBoolean),
	member(
		12,
		"listOfTrafficVolumes",
		listOf("", trafficVolumes),
	),
	member(13, "recordOpeningTime", kindHex),
	member(14, "duration", kindInteger),
	member(15, "causeForRecClosing", kindInteger),
	member(16, "diagnostics", oneOf(diagnostics)),
	member(
		17,
		"listOfRecordSequenceNumber",
		listOf("", addressSequenceNumberLists),
	),
	member(18, "nodeID", kindText),
	member(19, "recordExtensions", kindInteger),
	member(20, "localSequenceNumber", kindHex),
	member(21, "apnSelectionMode", kindInteger),
	member(22, "servedMSISDN", kindHex),
	member(23, "chargingCharacteristics", kindHex),
	member(24, "chChSelectionMode", kindInteger),
	member(25, "iMSsignalingContext", kindNull),
	member(27, "servingNodePLMNIdentifier", kindHex),
	member(29, "servedIMEISV", kindHex),
	member(30, "rATType", kindInteger),
	member(31, "mSTimeZone", kindHex),
	member(32, "userLocationInformation", kindHex),
	member(34, "sGWChange", kindBoolean),
	member(35, "servingNodeType", listOf("", servingNodeTypes)),
	member(36, "p-GWAddressUsed", oneOf(ipAddress)),
	member(37, "p-GWPLMNIdentifier", kindHex),
	member(38, "startTime", kindHex),
	member(39, "stopTime", kindHex),
	member(40, "pDNConnectionID", kindInteger),
	member(
		41,
		"chgLocalSeqNoList",
		listOf("", addressSequenceNumberLists),
	),
	member(42, "consolidationResult", kindInteger),
	member(43, "iMSIunauthenticatedFlag", kindNull),
	member(47, "dynamicAddressFlagExt", kindBoolean),
	member(100, "servedPDPPDNAddressExt", oneOf(pdpAddress)),
	member(
		101,
		"userCSGInformation",
		block("UserCSGInformation", anyOrder, userCsgInformation),
	),
}

var pgwRecord = []field{
	member(0, "recordType", kindInteger),
	member(3, "servedIMSI", kindHex),
	member(4, "p-GWAddress", oneOf(ipAddress)),
	member(5, "chargingID", kindInteger),
	member(6, "servingNodeAddress", listOf("", ipAddress)),
	member(7, "accessPointNameNI", kindText),
	member(8, "pdpPDNType", kindHex),
	member(9, "servedPDPPDNAddress", oneOf(pdpAddress)),
	member(11, "dynamicAddressFlag", kindBoolean),
	member(
		12,
		"listOfTrafficVolumes",
		listOf("", trafficVolumes),
	),
	member(13, "recordOpeningTime", kindHex),
	member(14, "duration", kindInteger),
	member(15, "causeForRecClosing", kindInteger),
	member(16, "diagnostics", oneOf(diagnostics)),
	member(
		17,
		"listOfRecordSequenceNumber",
		listOf("", addressSequenceNumberLists),
	),
	member(18, "nodeID", kindText),
	member(19, "recordExtensions", kindInteger),
	member(20, "localSequenceNumber", kindHex),
	member(21, "apnSelectionMode", kindInteger),
	member(22, "servedMSISDN", kindHex),
	member(23, "chargingCharacteristics", kindHex),
	member(24, "chChSelectionMode", kindInteger),
	member(25, "iMSsignalingContext", kindNull),
	member(26, "externalChargingID", kindHex),
	member(27, "servingNodePLMNIdentifier", kindHex),
	member(29, "servedIMEISV", kindHex),
	member(30, "rATType", kindInteger),
	member(31, "mSTimeZone", kindHex),
	member(32, "userLocationInformation", kindHex),
	member(34, "listOfServiceData", listOf("", serviceData)),
	member(35, "servingNodeType", listOf("", servingNodeTypes)),
	member(
		36,
		"servedMNNAI",
		block("SubscriptionID", anyOrder, subscriptionID),
	),
	member(37, "p-GWPLMNIdentifier", kindHex),
	member(38, "startTime", kindHex),
	member(39, "stopTime", kindHex),
	member(41, "pDNConnectionID", kindInteger),
	member(
		42,
		"chgLocalSeqNoList",
		listOf("", addressSequenceNumberLists),
	),
	member(43, "consolidationResult", kindInteger),
	member(44, "iMSIunauthenticatedFlag", kindNull),
	member(45, "threeGPP2UserLocationInformation", kindHex),
	member(
		46,
		"tWANUserLocationInformation",
		block("TWANUserLocationInfo", anyOrder, twanUserLocation),
	),
	member(47, "dynamicAddressFlagExt", kindBoolean),
	member(
		55,
		"ePCQoSInformation",
		block("EPCQoSInformation", anyOrder, epcQos),
	),
	member(101, "roamingIndicator", kindInteger),
	member(102, "diameterSessionID", kindText),
	member(103, "servedPDPPDNAddressExt", oneOf(pdpAddress)),
	member(
		105,
		"userCSGInformation",
		block("UserCSGInformation", anyOrder, userCsgInformation),
	),
	member(
		106,
		"pSFurnishChargingInformation",
		block(
			"PSFurnishChargingInformation",
			anyOrder,
			psFurnishChargingInformation,
		),
	),
}

var loadedRecords = []field{
	member(
		20,
		"",
		block("SGSNPDPRecord", anyOrder, sgsnPdpRecord),
	),
	member(78, "", block("SGWRecord", anyOrder, sgwRecord)),
	member(79, "", block("PGWRecord", anyOrder, pgwRecord)),
}

var recordsNotLoaded = []recordName{
	{21, "GGSNPDPRecord"},
	{22, "SGSNMMRecord"},
	{23, "SGSNSMORecord"},
	{24, "SGSNSMTRecord"},
	{25, "SGSNMTLCSRecord"},
	{26, "SGSNMOLCSRecord"},
	{27, "SGSNNILCSRecord"},
	{29, "SGSNMBMSRecord"},
	{30, "GGSNMBMSRecord"},
	{80, "WLANRecord"},
	{86, "GWMBMSRecord"},
	{96, "EPDGRecord"},
	{200, "HSGWRecord"},
}
