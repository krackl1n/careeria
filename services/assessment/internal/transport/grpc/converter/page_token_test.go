package converter

import (
	"encoding/base64"
	"testing"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/krackl1n/careeria/contracts/gen/careeria/assessment/v1"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/readmodel"
	"github.com/krackl1n/careeria/services/assessment/internal/domain/session"
)

func TestToGetMyAssignedAssessmentsInput(t *testing.T) {
	actor := uuid.New()
	next := &readmodel.TimeCursor{CreatedAt: time.Now().UTC(), ID: uuid.New()}
	out, err := FromGetMyAssignedAssessmentsOutput(
		readmodel.AssignedPage{Next: next}, actor, []session.Status{session.Scheduled, session.InProgress},
	)
	if err != nil {
		t.Fatal(err)
	}

	scheduled := pb.SessionStatus_SESSION_STATUS_SCHEDULED
	active := pb.SessionStatus_SESSION_STATUS_IN_PROGRESS
	for _, tc := range []struct {
		name   string
		actor  uuid.UUID
		filter []pb.SessionStatus
		want   codes.Code
	}{
		{name: "same scope", actor: actor, filter: []pb.SessionStatus{scheduled, active}},
		{name: "reordered filters", actor: actor, filter: []pb.SessionStatus{active, scheduled}},
		{name: "filter changed", actor: actor, filter: []pb.SessionStatus{active}, want: codes.InvalidArgument},
		{name: "filter removed", actor: actor, want: codes.InvalidArgument},
		{name: "different actor", actor: uuid.New(), filter: []pb.SessionStatus{scheduled, active}, want: codes.InvalidArgument},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input, err := ToGetMyAssignedAssessmentsInput(&pb.GetMyAssignedAssessmentsRequest{
				Statuses: tc.filter, PageToken: out.GetNextPageToken(),
			}, tc.actor, 17)
			if status.Code(err) != tc.want {
				t.Fatalf("cursor error %v", err)
			}
			if err == nil && (input.Limit != 17 || input.Cursor == nil || *input.Cursor != *next) {
				t.Fatalf("continuation changed %v", input)
			}
		})
	}
}

func TestToListCompanyTemplatesInput(t *testing.T) {
	company := uuid.New()
	next := &readmodel.TimeCursor{CreatedAt: time.Now().UTC(), ID: uuid.New()}
	out, err := FromListCompanyTemplatesOutput(readmodel.TemplatePage{Next: next}, company)
	if err != nil {
		t.Fatal(err)
	}
	valid := out.GetNextPageToken()
	raw, err := base64.RawURLEncoding.DecodeString(valid)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		id    uuid.UUID
		token string
		want  codes.Code
	}{
		{name: "valid", id: company, token: valid},
		{name: "other company", id: uuid.New(), token: valid, want: codes.InvalidArgument},
		{name: "invalid encoding", id: company, token: "???", want: codes.InvalidArgument},
		{name: "trailing document", id: company, token: base64.RawURLEncoding.EncodeToString(append(raw, '{', '}')), want: codes.InvalidArgument},
		{name: "zero company", id: uuid.Nil, token: valid, want: codes.InvalidArgument},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input, err := ToListCompanyTemplatesInput(&pb.ListCompanyTemplatesRequest{
				CompanyId: tc.id.String(), PageSize: 5, PageToken: tc.token,
			}, 20)
			if status.Code(err) != tc.want {
				t.Fatalf("token error %v", err)
			}
			if err == nil && (input.Limit != 5 || input.Cursor == nil || *input.Cursor != *next) {
				t.Fatalf("continuation changed %v", input)
			}
		})
	}
}

func TestToGetAssessmentReportInput(t *testing.T) {
	id := uuid.New()
	cursor := &readmodel.TimeCursor{CreatedAt: time.Now().UTC(), ID: uuid.New()}
	for _, tc := range []struct {
		name  string
		scope pageScope
		want  codes.Code
	}{
		{name: "same session", scope: pageScope{Collection: "report", ResourceID: id}},
		{name: "different session", scope: pageScope{Collection: "report", ResourceID: uuid.New()}, want: codes.InvalidArgument},
		{name: "different list", scope: pageScope{Collection: "templates", ResourceID: id}, want: codes.InvalidArgument},
	} {
		t.Run(tc.name, func(t *testing.T) {
			token, err := encodeCursor(cursor, tc.scope)
			if err != nil {
				t.Fatal(err)
			}
			in, err := ToGetAssessmentReportInput(&pb.GetAssessmentReportRequest{SessionId: id.String(), PageToken: token}, 20)
			if status.Code(err) != tc.want {
				t.Fatalf("token error %v", err)
			}
			if err == nil && (in.Cursor == nil || *in.Cursor != *cursor) {
				t.Fatal("lost report cursor")
			}
		})
	}
}

func TestToListRevisionsInput(t *testing.T) {
	id := uuid.New()
	cursorID := uuid.New()
	for _, tc := range []struct {
		name     string
		resource uuid.UUID
		ordinal  uint32
		cursor   *uuid.UUID
		want     codes.Code
	}{
		{name: "valid", resource: id, ordinal: 9},
		{name: "wrong template", resource: uuid.New(), ordinal: 9, want: codes.InvalidArgument},
		{name: "missing ordinal", resource: id, want: codes.InvalidArgument},
		{name: "mixed cursors", resource: id, ordinal: 9, cursor: &cursorID, want: codes.InvalidArgument},
	} {
		t.Run(tc.name, func(t *testing.T) {
			token, err := encodeToken(pageToken{
				Version: 1, Scope: pageScope{Collection: "revisions", ResourceID: tc.resource}, Ordinal: tc.ordinal, ID: tc.cursor,
			})
			if err != nil {
				t.Fatal(err)
			}

			in, err := ToListRevisionsInput(&pb.ListRevisionsRequest{TemplateId: id.String(), PageToken: token}, 20)
			if status.Code(err) != tc.want {
				t.Fatalf("token error %v", err)
			}
			if err == nil && in.BeforeOrdinal != tc.ordinal {
				t.Fatal("lost ordinal cursor")
			}
		})
	}
}
