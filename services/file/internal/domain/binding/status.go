package binding

type Status string

const (
	Pending  Status = "PENDING"
	Active   Status = "ACTIVE"
	Released Status = "RELEASED"
)

func (s Status) RetainsFile() bool { return s == Pending || s == Active }
