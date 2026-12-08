package domain

import "fmt"

type RejectionKind int

const (
	Empty RejectionKind = iota
	Unreadable
	CutShort
	AlreadyLoaded
	PartlyLoaded
	WrongRowCount
)

type Rejection struct {
	Kind     RejectionKind
	Problem  string
	Records  int
	Rows     uint64
	Expected uint64
	Loaded   uint64
	Sent     uint64
	Table    string
}

// These texts go into the reason file next to a failed file and into the
// mail, so people and scripts may already rely on them.
func (r Rejection) String() string {
	switch r.Kind {
	case Empty:
		return "the file is empty"
	case Unreadable:
		return "the file cannot be read: " + r.Problem
	case CutShort:
		return fmt.Sprintf("the file is cut short or damaged, nothing was loaded, %d records could be read", r.Records)
	case AlreadyLoaded:
		return fmt.Sprintf("a file with this name was already loaded: %d rows are in %s", r.Rows, r.Table)
	case PartlyLoaded:
		return fmt.Sprintf("an earlier load stopped part way: %d of %d rows are in %s", r.Rows, r.Expected, r.Table)
	default:
		return fmt.Sprintf("%d rows are in %s after the insert, %d were sent", r.Loaded, r.Table, r.Sent)
	}
}

type FileOutcome struct {
	Problems  int
	Rejection *Rejection
}

func (o FileOutcome) IsLoaded() bool {
	return o.Rejection == nil
}

type Outputs struct {
	SQL    []byte
	Report string
}
