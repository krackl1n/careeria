package verification

type State string

const (
	Unverified     State = "UNVERIFIED"
	AwaitingReview State = "PENDING"
	Verified       State = "VERIFIED"
	Declined       State = "REJECTED"
)

func (v State) Valid() bool {
	switch v {
	case Unverified, AwaitingReview, Verified, Declined:
		return true
	default:
		return false
	}
}
