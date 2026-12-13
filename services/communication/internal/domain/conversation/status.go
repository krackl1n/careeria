package conversation

type Status string

const (
	Active   Status = "ACTIVE"
	ReadOnly Status = "READ_ONLY"
	Archived Status = "ARCHIVED"
)

func (s Status) Valid() bool {
	return s == Active || s == ReadOnly || s == Archived
}
