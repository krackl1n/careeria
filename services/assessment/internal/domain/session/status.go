package session

type Status string

const (
	Scheduled  Status = "SCHEDULED"
	InProgress Status = "IN_PROGRESS"
	Submitted  Status = "SUBMITTED"
	Evaluated  Status = "EVALUATED"
	Expired    Status = "EXPIRED"
)

func (v Status) Valid() bool {
	switch v {
	case Scheduled, InProgress, Submitted, Evaluated, Expired:
		return true
	default:
		return false
	}
}
