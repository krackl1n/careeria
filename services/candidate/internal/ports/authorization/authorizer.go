package authorization

import (
	"context"

	"github.com/krackl1n/careeria/services/candidate/internal/domain/access"
)

type Authorizer interface {
	Check(context.Context, access.Request) (bool, error)
}
