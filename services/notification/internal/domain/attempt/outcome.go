package attempt

import (
	"errors"

	domain "github.com/krackl1n/careeria/services/notification/internal/domain"
)

type Outcome struct {
	Status     Status
	MessageID  string
	ErrorClass string
	Retry      bool
}

func RecipientFailure(err error) Outcome {
	permanent := errors.Is(err, domain.ErrNotFound) || errors.Is(err, domain.ErrEmailUnavailable) || errors.Is(err, domain.ErrInvalid)
	return Outcome{Status: Failed, ErrorClass: "RECIPIENT_UNAVAILABLE", Retry: !permanent}
}

func ProviderOutcome(id string, err error) Outcome {
	switch {
	case err == nil:
		return Outcome{Status: Succeeded, MessageID: id}
	case errors.Is(err, domain.ErrDeliveryUnknown):
		return Outcome{Status: Unknown, ErrorClass: "ACK_UNKNOWN", Retry: true}
	case errors.Is(err, domain.ErrDeliveryRejected), errors.Is(err, domain.ErrInvalid):
		return Outcome{Status: Failed, ErrorClass: "REJECTED"}
	default:
		return Outcome{Status: Failed, ErrorClass: "PROVIDER_UNAVAILABLE", Retry: true}
	}
}
