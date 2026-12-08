package profile

type SearchStatus string

const (
	NotLooking   SearchStatus = "NOT_LOOKING"
	OpenToWork   SearchStatus = "OPEN_TO_WORK"
	OpenToOffers SearchStatus = "OPEN_TO_OFFERS"
)

func (s SearchStatus) Valid() bool { return s == NotLooking || s == OpenToWork || s == OpenToOffers }
