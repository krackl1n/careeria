package resumeversion

type Status string

const (
	Uploading Status = "UPLOADING"
	Checking  Status = "CHECKING"
	Ready     Status = "READY"
	Rejected  Status = "REJECTED"
	Expired   Status = "EXPIRED"
	Cancelled Status = "CANCELLED"
)
