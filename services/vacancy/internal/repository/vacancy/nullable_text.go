package vacancy

import "github.com/jackc/pgx/v5/pgtype"

func nullableText(v pgtype.Text) *string {
	if !v.Valid {
		return nil
	}

	value := v.String
	return &value
}
