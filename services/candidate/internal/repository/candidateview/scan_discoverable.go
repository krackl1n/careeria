package candidateview

import (
	"context"
	"encoding/json"

	view "github.com/krackl1n/careeria/services/candidate/internal/domain/candidateview"
	"github.com/krackl1n/careeria/services/candidate/internal/repository/pgutil"
)

// ScanDiscoverable returns a bounded raw page, never an authorization decision.
// A use case must continue after the last examined row if FGA filters the page.
func (r *PostgresReader) ScanDiscoverable(ctx context.Context, limit int, cursor *view.Cursor) (view.Page, error) {
	if err := pgutil.Page(limit, cursor); err != nil {
		return view.Page{}, err
	}
	var at, id any
	if cursor != nil {
		at = cursor.CreatedAt
		id = cursor.ID
	}
	rows, err := r.client.Executor(ctx).Query(ctx, "SELECT "+cardSQL+`,p.created_at FROM public.candidate_profiles p WHERE p.lifecycle='ACTIVE' AND p.visibility='RECRUITERS' AND ($1::timestamptz IS NULL OR (p.created_at,p.id)<($1,$2::uuid)) ORDER BY p.created_at DESC,p.id DESC LIMIT $3`, at, id, limit+1)
	if err != nil {
		return view.Page{}, pgutil.Error("scan candidates", err)
	}
	defer rows.Close()
	result := view.Page{Candidates: []view.Card{}}
	var last view.Cursor
	for rows.Next() {
		var raw []byte
		var c view.Cursor
		if err := rows.Scan(&raw, &c.CreatedAt); err != nil {
			return view.Page{}, err
		}
		if len(result.Candidates) == limit {
			result.Next = &last
			break
		}
		var item view.Card
		if err := json.Unmarshal(raw, &item); err != nil {
			return view.Page{}, err
		}
		c.ID = item.CandidateID
		last = c
		result.Candidates = append(result.Candidates, item)
	}
	return result, pgutil.Error("scan candidates", rows.Err())
}
