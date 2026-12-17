package channel

type Channel string

const (
	InApp Channel = "IN_APP"
	Email Channel = "EMAIL"
)

func (c Channel) Valid() bool { return c == InApp || c == Email }
