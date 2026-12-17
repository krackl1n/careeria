package participant

type Status string

const (
	Active  Status = "ACTIVE"
	Removed Status = "REMOVED"
)

func (s Status) Valid() bool {
	return s == Active || s == Removed
}
