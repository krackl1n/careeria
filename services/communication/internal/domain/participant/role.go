package participant

type Role string

const (
	Owner  Role = "OWNER"
	Member Role = "MEMBER"
)

func (r Role) Valid() bool {
	return r == Owner || r == Member
}
