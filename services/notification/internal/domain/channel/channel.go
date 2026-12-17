package channel

type Channel string

const (
	InApp Channel = "IN_APP"
	Email Channel = "EMAIL"
	Push  Channel = "PUSH"
	SMS   Channel = "SMS"
)

func (c Channel) Valid() bool { return c == InApp || c == Email || c == Push || c == SMS }
