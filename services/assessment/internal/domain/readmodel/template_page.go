package readmodel

import (
	"github.com/krackl1n/careeria/services/assessment/internal/domain/template"
)

type TemplatePage struct {
	Templates []*template.Template
	Next      *TimeCursor
}
