package converter

import (
	"strings"
	"time"

	"github.com/google/uuid"
	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/value"
	dto "github.com/krackl1n/careeria/services/candidate/internal/dto"
	datepb "google.golang.org/genproto/googleapis/type/date"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func UUID(raw string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, domain.ErrInvalid
	}

	return id, nil
}

func optionalUUID(raw *string) (*uuid.UUID, error) {
	if raw == nil {
		return nil, nil
	}

	id, err := UUID(*raw)
	if err != nil {
		return nil, err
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

func calendar(d *datepb.Date) (*value.Date, error) {
	if d == nil {
		return nil, nil
	}

	v := value.Date{
		Year:  int(d.Year),
		Month: time.Month(d.Month),
		Day:   int(d.Day),
	}
	if err := v.Validate(); err != nil {
		return nil, err
	}

	return &v, nil
}

func date(d *value.Date) *datepb.Date {
	if d == nil {
		return nil
	}

	return &datepb.Date{
		Year:  int32(d.Year),
		Month: int32(d.Month),
		Day:   int32(d.Day),
	}
}

func enumName(v int32, names map[int32]string, prefix string, optional bool) (string, error) {
	name, ok := names[v]
	if !ok {
		return "", domain.ErrInvalid
	}

	if v == 0 {
		if optional {
			return "", nil
		}

		return "", domain.ErrInvalid
	}

	return strings.TrimPrefix(name, prefix), nil
}

func enumValue[T ~int32](v, prefix string, values map[string]int32) T {
	if v == "" {
		return 0
	}

	return T(values[prefix+v])
}

func target(actor uuid.UUID, id string, version int64) (dto.Target, error) {
	parsed, err := UUID(id)
	if err != nil {
		return dto.Target{}, err
	}

	return dto.Target{
		ActorID:                actor,
		CandidateID:            parsed,
		ExpectedProfileVersion: version,
	}, nil
}
