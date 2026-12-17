package revision

type Status string

const (
	Draft     Status = "DRAFT"
	Published Status = "PUBLISHED"
)

func (v Status) Valid() bool {
	switch v {
	case Draft, Published:
		return true
	default:
		return false
	}
}
