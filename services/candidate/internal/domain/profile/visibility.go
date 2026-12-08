package profile

type Visibility string

const (
	Private    Visibility = "PRIVATE"
	Recruiters Visibility = "RECRUITERS"
)

func (v Visibility) Valid() bool { return v == Private || v == Recruiters }
