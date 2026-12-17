package file

type State string

const (
	Uploading State = "UPLOADING"
	Checking  State = "CHECKING"
	Ready     State = "READY"
	Rejected  State = "REJECTED"
	Deleting  State = "DELETING"
	Deleted   State = "DELETED"
)

func (s State) Valid() bool {
	return s == Uploading || s == Checking || s == Ready || s == Rejected || s == Deleting || s == Deleted
}
