package role

type Role string

const (
	Owner         Role = "OWNER"
	Admin         Role = "ADMIN"
	Recruiter     Role = "RECRUITER"
	HiringManager Role = "HIRING_MANAGER"
)

func (v Role) Valid() bool {
	switch v {
	case Owner, Admin, Recruiter, HiringManager:
		return true
	default:
		return false
	}
}

func (r Role) CanBeInvited() bool { return r.Valid() && r != Owner }
