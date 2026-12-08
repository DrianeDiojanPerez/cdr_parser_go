package domain

type Parsed struct {
	SQL         []byte
	RowBinary   []byte
	Records     int
	Report      Report
	DecodedText []byte
}
