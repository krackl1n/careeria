package message

type Status string

const (
	Sent        Status = "SENT"
	Edited      Status = "EDITED"
	SoftDeleted Status = "SOFT_DELETED"
)

func (s Status) Valid() bool {
	return s == Sent || s == Edited || s == SoftDeleted
}
