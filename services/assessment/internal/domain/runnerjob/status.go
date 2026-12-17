package runnerjob

type Status string

const (
	Pending     Status = "PENDING"
	Dispatching Status = "DISPATCHING"
	Dispatched  Status = "DISPATCHED"
	Retry       Status = "RETRY"
	Failed      Status = "FAILED"
)

func (v Status) Valid() bool {
	switch v {
	case Pending, Dispatching, Dispatched, Retry, Failed:
		return true
	default:
		return false
	}
}
