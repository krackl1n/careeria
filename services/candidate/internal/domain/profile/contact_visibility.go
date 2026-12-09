package profile

type ContactVisibility string

const (
	Hidden               ContactVisibility = "HIDDEN"
	AuthorizedRecruiters ContactVisibility = "AUTHORIZED_RECRUITERS"
)

func (v ContactVisibility) Valid() bool { return v == Hidden || v == AuthorizedRecruiters }
