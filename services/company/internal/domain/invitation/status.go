package invitation

type Status string

const (
	Pending  Status = "PENDING"
	Accepted Status = "ACCEPTED"
	Revoked  Status = "REVOKED"
	Expired  Status = "EXPIRED"
)

func (v Status) Valid() bool {
	switch v {
	case Pending, Accepted, Revoked, Expired:
		return true
	default:
		return false
	}
}
