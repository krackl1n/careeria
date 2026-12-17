package company

type Lifecycle string

const (
	Active  Lifecycle = "ACTIVE"
	Blocked Lifecycle = "BLOCKED"
)

func (v Lifecycle) Valid() bool {
	switch v {
	case Active, Blocked:
		return true
	default:
		return false
	}
}
