package domain

import "bytes"

const DefaultTable = "cdrtable_082021"

const Columns = "filename,recordtype, servicecentre,servedimsi,servedimei,servedmsisdn,recordingentity,callingnumber, callednumber, dialleddigits, recordopeningtime, answertime, releasetime, mscincomingtkgp, incomingtkgpname, mscoutgoingtkgp, outgoingtkgpname, globalcallreferenceid, diagnostics, duration, causeofclosing, callreference, locationarea, plmnId, cellid, teleservicecode, transparencyindicator, roaming_partner_id, recordsequenceno, subtype, processStatus, originationnumber, destinationnumber, originationtime, servicekey, levelofcamelservice,defaultcallhandling, iscamelcall,sgsnaddress,ggsnaddress,chargingid,servedpdpaddress,accesspointnameni,accesspointnameoi,dataVolumegprsdownlink,datavolumegprsuplink,sscode,causeforrecclosing,callingparty_roaming_ind,calledparty_roaming_ind,sGWaddress,servedPDPPDNaddress,pGWaddressUsed,pDNconnectionID,servedPDPPDNaddressExt,connectednumber,routingnumber,roamingnumber"

const ColumnCount = 58

var mobileCallingPrefixes = [][]byte{
	[]byte("143A"), []byte("113A"), []byte("1438"), []byte("1218"),
	[]byte("123A"), []byte("1238"), []byte("1138"),
}

type Record struct {
	Filename               []byte
	RecordType             []byte
	ServiceCentre          []byte
	IMSI                   []byte
	IMEI                   []byte
	ServedMSISDN           []byte
	RecordingEntity        []byte
	CallingNumber          []byte
	CalledNumber           []byte
	ConnectedNumber        []byte
	RoutingNumber          []byte
	RoamingNumber          []byte
	OriginationNumber      []byte
	DestinationNumber      []byte
	DialledDigits          []byte
	RecordOpeningTime      []byte
	SeizureTime            []byte
	AnswerTime             []byte
	ReleaseTime            []byte
	OriginationTime        []byte
	MscIncomingTKGP        []byte
	IncomingTKGPName       []byte
	MscOutgoingTKGP        []byte
	OutgoingTKGPName       []byte
	Duration               []byte
	CauseOfClosing         []byte
	CallReference          []byte
	LocationArea           []byte
	PlmnID                 []byte
	ServingNodePlmn        []byte
	PgwPlmn                []byte
	CellID                 []byte
	TeleServiceCode        []byte
	RoamingPartnerID       []byte
	PgwRoamingPartnerID    []byte
	RecordSequenceNo       []byte
	ServiceKey             []byte
	LevelOfCamelService    []byte
	DefaultCallHandling    []byte
	IsCamelCall            []byte
	SgsnAddress            []byte
	GgsnAddress            []byte
	ChargingID             []byte
	ServedPdpAddress       []byte
	AccessPointNameNI      []byte
	AccessPointNameOI      []byte
	DataVolumeDownlink     []byte
	DataVolumeUplink       []byte
	SsCode                 []byte
	CauseForRecClosing     []byte
	CallingPartyRoamingInd []byte
	CalledPartyRoamingInd  []byte
	SgwAddress             []byte
	ServedPdpPdnAddress    []byte
	PgwAddress             []byte
	PdnConnectionID        []byte
	ServedPdpPdnAddressExt []byte
}

func firstNonEmpty(first, second []byte) []byte {
	if len(first) == 0 {
		return second
	}

	return first
}

func (r *Record) hasType(recordType string) bool {
	return string(r.RecordType) == recordType
}

func (r *Record) callingNumberColumn() []byte {
	calling := r.CallingNumber

	switch string(r.RecordType) {
	case "MOCallRecord", "SGSNPDPRecord", "SGWRecord", "PGWRecord", "MOSMSRecord":
		return r.ServedMSISDN
	case "MTSMSRecord":
		return r.OriginationNumber
	case "MTCallRecord", "MCFCallRecord":
		for _, prefix := range mobileCallingPrefixes {
			if bytes.HasPrefix(calling, prefix) {
				return calling[4:]
			}
		}

		return calling
	case "OutGatewayRecord", "IncGatewayRecord":
		return bytes.TrimPrefix(calling, []byte("1A"))
	default:
		return calling
	}
}

func (r *Record) calledNumberColumn() []byte {
	switch string(r.RecordType) {
	case "MOSMSRecord":
		return r.DestinationNumber
	case "MTSMSRecord", "MTCallRecord":
		return r.ServedMSISDN
	default:
		return r.CalledNumber
	}
}

func (r *Record) plmnColumn() []byte {
	switch string(r.RecordType) {
	case "PGWRecord":
		return firstNonEmpty(r.ServingNodePlmn, r.PgwPlmn)
	case "SGWRecord":
		return r.ServingNodePlmn
	default:
		return r.PlmnID
	}
}

func (r *Record) columnValues() [ColumnCount][]byte {
	servedMSISDN := r.ServedMSISDN
	if r.hasType("MOCallRecord") {
		servedMSISDN = r.IMSI
	}

	openingTime := r.RecordOpeningTime
	if r.hasType("CommonEquipRecord") {
		openingTime = r.SeizureTime
	}

	roamingPartner := r.RoamingPartnerID
	if r.hasType("PGWRecord") {
		roamingPartner = firstNonEmpty(r.RoamingPartnerID, r.PgwRoamingPartnerID)
	}

	return [ColumnCount][]byte{
		r.Filename,
		r.RecordType,
		r.ServiceCentre,
		r.IMSI,
		r.IMEI,
		servedMSISDN,
		r.RecordingEntity,
		r.callingNumberColumn(),
		r.calledNumberColumn(),
		r.DialledDigits,
		openingTime,
		r.AnswerTime,
		r.ReleaseTime,
		r.MscIncomingTKGP,
		r.IncomingTKGPName,
		r.MscOutgoingTKGP,
		r.OutgoingTKGPName,
		nil,
		nil,
		r.Duration,
		r.CauseOfClosing,
		r.CallReference,
		r.LocationArea,
		r.plmnColumn(),
		r.CellID,
		// The teleservice code column has always been empty in the loaded
		// tables. It stays empty here until they are meant to change.
		nil,
		nil,
		roamingPartner,
		r.RecordSequenceNo,
		nil,
		nil,
		r.OriginationNumber,
		r.DestinationNumber,
		r.OriginationTime,
		r.ServiceKey,
		r.LevelOfCamelService,
		r.DefaultCallHandling,
		r.IsCamelCall,
		r.SgsnAddress,
		r.GgsnAddress,
		r.ChargingID,
		r.ServedPdpAddress,
		r.AccessPointNameNI,
		r.AccessPointNameOI,
		r.DataVolumeDownlink,
		r.DataVolumeUplink,
		r.SsCode,
		r.CauseForRecClosing,
		r.CallingPartyRoamingInd,
		r.CalledPartyRoamingInd,
		r.SgwAddress,
		r.ServedPdpPdnAddress,
		r.PgwAddress,
		r.PdnConnectionID,
		r.ServedPdpPdnAddressExt,
		r.ConnectedNumber,
		r.RoutingNumber,
		r.RoamingNumber,
	}
}

func (r *Record) AppendInsertStatement(table string, sql []byte) []byte {
	sql = append(sql, "Insert into "...)
	sql = append(sql, table...)
	sql = append(sql, " ("...)
	sql = append(sql, Columns...)
	sql = append(sql, ") values ("...)

	for i, value := range r.columnValues() {
		if i > 0 {
			sql = append(sql, ',')
		}

		sql = append(sql, '\'')
		sql = append(sql, value...)
		sql = append(sql, '\'')
	}

	return append(sql, ");\n"...)
}

// In the RowBinary format of ClickHouse a String is its length as a
// varint and then the bytes, with nothing escaped.
func (r *Record) AppendRowBinary(rows []byte) []byte {
	for _, value := range r.columnValues() {
		length := len(value)

		for length >= 0x80 {
			rows = append(rows, byte(length)|0x80)
			length >>= 7
		}

		rows = append(rows, byte(length))
		rows = append(rows, value...)
	}

	return rows
}
