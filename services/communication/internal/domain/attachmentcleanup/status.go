package attachmentcleanup

type State string

const (
	Pending    State = "PENDING"
	Processing State = "PROCESSING"
	Retry      State = "RETRY"
	Succeeded  State = "SUCCEEDED"
	Failed     State = "FAILED"
)
