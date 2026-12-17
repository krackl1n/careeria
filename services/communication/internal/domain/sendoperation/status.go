package sendoperation

type Status string

const (
	Preparing Status = "PREPARING"
	Ready     Status = "READY"
	Sent      Status = "SENT"
	Failed    Status = "FAILED"
)

func (s Status) Valid() bool {
	return s == Preparing || s == Ready || s == Sent || s == Failed
}
