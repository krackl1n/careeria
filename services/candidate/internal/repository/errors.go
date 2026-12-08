package repository

import "github.com/krackl1n/careeria/apperr"

var ErrUnavailable = apperr.New(apperr.TypeUnavailable, "candidate_storage_unavailable", "storage unavailable", nil)
