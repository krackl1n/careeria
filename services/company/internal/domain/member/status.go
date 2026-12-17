package member

type Status string

const (
	Active    Status = "ACTIVE"
	Suspended Status = "SUSPENDED"
	Removed   Status = "REMOVED"
)

func (v Status) Valid() bool {
	switch v {
	case Active, Suspended, Removed:
		return true
	default:
		return false
	}
}
