package repository

import "github.com/krackl1n/careeria/apperr"

var ErrUnavailable = apperr.New(apperr.TypeUnavailable, "vacancy_storage_unavailable", "storage unavailable", nil)
var ErrTransactionRequired = apperr.New(apperr.TypeInternal, "vacancy_storage_transaction_required", "repository operation requires transaction", nil)
