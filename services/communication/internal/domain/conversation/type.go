package conversation

type Type string

const (
	Direct      Type = "DIRECT"
	Application Type = "APPLICATION"
	Interview   Type = "INTERVIEW"
)

func (t Type) Valid() bool {
	return t == Direct || t == Application || t == Interview
}

func (t Type) Contextual() bool {
	return t == Application || t == Interview
}
