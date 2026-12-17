package job

type Status string

const (
	Pending    Status = "PENDING"
	Processing Status = "PROCESSING"
	Retry      Status = "RETRY"
	Succeeded  Status = "SUCCEEDED"
	Failed     Status = "FAILED"
	Cancelled  Status = "CANCELLED"
)
