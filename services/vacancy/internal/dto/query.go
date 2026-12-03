package dto

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/vacancy/internal/readmodel"
)

type View int

const (
	ViewPublic View = iota
	ViewCompany
)

type ListInput struct {
	CompanyID uuid.UUID
	View      View
	PageSize  int
	Cursor    *readmodel.Cursor
}
