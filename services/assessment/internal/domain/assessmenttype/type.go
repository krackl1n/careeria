package assessmenttype

type Type string

const (
	PracticalCode Type = "PRACTICAL_CODE"
	LiveCoding    Type = "LIVE_CODING"
)

func (v Type) Valid() bool {
	switch v {
	case PracticalCode, LiveCoding:
		return true
	default:
		return false
	}
}
