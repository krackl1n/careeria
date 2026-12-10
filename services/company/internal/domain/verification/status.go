package verification

type Status string

const (
	Pending    Status = "PENDING"
	Approved   Status = "APPROVED"
	Rejected   Status = "REJECTED"
	Cancelled  Status = "CANCELLED"
	Superseded Status = "SUPERSEDED"
)

func (v Status) Valid() bool {
	switch v {
	case Pending, Approved, Rejected, Cancelled, Superseded:
		return true
	default:
		return false
	}
}
