package uploadsession

type State string

const (
	Initializing State = "INITIALIZING"
	Uploading    State = "UPLOADING"
	Completing   State = "COMPLETING"
	Completed    State = "COMPLETED"
	Cancelled    State = "CANCELLED"
	Expired      State = "EXPIRED"
)

func (s State) Terminal() bool { return s == Completed || s == Cancelled || s == Expired }

func (s State) Open() bool { return s == Initializing || s == Uploading || s == Completing }
