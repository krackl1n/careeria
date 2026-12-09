package converter

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/krackl1n/careeria/apperr"
	datepb "google.golang.org/genproto/googleapis/type/date"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type ResumeTarget struct {
	ActorID                uuid.UUID
	CandidateID            uuid.UUID
	ExpectedProfileVersion int64
}

type ProfileTarget struct {
	ActorID                uuid.UUID
	CandidateID            uuid.UUID
	ExpectedProfileVersion int64
}

func UUID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	return id, nil
}

func optionalUUID(raw *string) (*uuid.UUID, error) {
	if raw == nil {
		return nil, nil
	}

	id, err := UUID(*raw)
	if err != nil {
		return nil, apperr.Wrap("converter.optionalUUID", err)
	}

	return &id, nil
}

func idString(id *uuid.UUID) *string {
	if id == nil {
		return nil
	}

	s := id.String()
	return &s
}

func stamp(t time.Time) *timestamppb.Timestamp {
	if t.IsZero() {
		return nil
	}

	return timestamppb.New(t)
}

func optionalStamp(t *time.Time) *timestamppb.Timestamp {
	if t == nil {
		return nil
	}

	return stamp(*t)
}

func calendar(d *datepb.Date) (time.Time, error) {
	if d == nil {
		return time.Time{}, nil
	}
	t := time.Date(int(d.Year), time.Month(d.Month), int(d.Day), 0, 0, 0, 0, time.UTC)
	if d.Year < 1 || d.Year > 9999 || t.Year() != int(d.Year) || t.Month() != time.Month(d.Month) || t.Day() != int(d.Day) {
		return time.Time{}, apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}
	return t, nil
}

func date(d time.Time) *datepb.Date {
	if d.IsZero() {
		return nil
	}
	return &datepb.Date{
		Year:  int32(d.Year()),
		Month: int32(d.Month()),
		Day:   int32(d.Day()),
	}
}

func enumName(v int32, names map[int32]string, prefix string, optional bool) (string, error) {
	name, ok := names[v]
	if !ok {
		return "", apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	if v == 0 {
		if optional {
			return "", nil
		}

		return "", apperr.New(apperr.TypeInvalidArgument, "candidate_rpc_invalid_input", "invalid request data", nil)
	}

	return strings.TrimPrefix(name, prefix), nil
}

func enumValue[T ~int32](v, prefix string, values map[string]int32) T {
	if v == "" {
		return 0
	}

	return T(values[prefix+v])
}

func target(actor uuid.UUID, id string, version int64) (ProfileTarget, error) {
	parsed, err := UUID(id)
	if err != nil {
		return ProfileTarget{}, apperr.Wrap("converter.target", err)
	}

	return ProfileTarget{
		ActorID:                actor,
		CandidateID:            parsed,
		ExpectedProfileVersion: version,
	}, nil
}

func resumeTarget(actor uuid.UUID, id string, version int64) (ResumeTarget, error) {
	target, err := target(actor, id, version)
	return ResumeTarget{
		ActorID:                target.ActorID,
		CandidateID:            target.CandidateID,
		ExpectedProfileVersion: target.ExpectedProfileVersion,
	}, apperr.Wrap("converter.resumeTarget", err)
}

func companyID(raw *string) (uuid.UUID, error) {
	if raw == nil {
		return uuid.Nil, nil
	}
	return UUID(*raw)
}

func companyIDString(id uuid.UUID) *string {
	if id == uuid.Nil {
		return nil
	}
	s := id.String()
	return &s
}
