package testutil

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
	a "github.com/krackl1n/careeria/services/hiring/internal/domain/application"
	e "github.com/krackl1n/careeria/services/hiring/internal/domain/event"
	i "github.com/krackl1n/careeria/services/hiring/internal/domain/interview"
	o "github.com/krackl1n/careeria/services/hiring/internal/domain/offer"
)

type transactionKey struct{}
type transaction struct{ parent uuid.UUID }
type Store struct {
	mu           sync.Mutex
	Apps         map[uuid.UUID]*a.JobApplication
	Interviews   map[uuid.UUID]*i.Interview
	Offers       map[uuid.UUID]*o.JobOffer
	Messages     []e.Message
	FailOutbox   bool
	FailOutboxAt int
}

func NewStore() *Store {
	return &Store{
		Apps:       map[uuid.UUID]*a.JobApplication{},
		Interviews: map[uuid.UUID]*i.Interview{},
		Offers:     map[uuid.UUID]*o.JobOffer{},
	}
}

func InTransaction(ctx context.Context) bool { return ctx.Value(transactionKey{}) != nil }
func (s *Store) guard(ctx context.Context) func() {
	if InTransaction(ctx) {
		return func() {}
	}
	s.mu.Lock()
	return s.mu.Unlock
}

func appCopy(v *a.JobApplication) *a.JobApplication {
	c := *v
	c.History = append([]a.StageTransition(nil), v.History...)
	return &c
}

func interviewCopy(v *i.Interview) *i.Interview {
	c := *v
	c.Participants = append([]i.Participant(nil), v.Participants...)
	c.Feedbacks = append([]i.Feedback(nil), v.Feedbacks...)
	return &c
}

func offerCopy(v *o.JobOffer) *o.JobOffer { c := *v; return &c }
func (s *Store) Do(ctx context.Context, fn func(context.Context) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot := NewStore()
	for id, v := range s.Apps {
		snapshot.Apps[id] = appCopy(v)
	}
	for id, v := range s.Interviews {
		snapshot.Interviews[id] = interviewCopy(v)
	}
	for id, v := range s.Offers {
		snapshot.Offers[id] = offerCopy(v)
	}
	snapshot.Messages = append([]e.Message(nil), s.Messages...)
	if err := fn(context.WithValue(ctx, transactionKey{}, &transaction{})); err != nil {
		s.Apps = snapshot.Apps
		s.Interviews = snapshot.Interviews
		s.Offers = snapshot.Offers
		s.Messages = snapshot.Messages
		return err
	}
	return nil
}

func requireTransaction(ctx context.Context) error {
	if !InTransaction(ctx) {
		return errors.New("test repository mutation requires transaction")
	}
	return nil
}

func requireParent(ctx context.Context, id uuid.UUID) error {
	t, ok := ctx.Value(transactionKey{}).(*transaction)
	if !ok || t.parent != id {
		return errors.New("application must be locked before its child")
	}
	return nil
}

type Applications struct{ S *Store }

func (r Applications) GetByID(ctx context.Context, id uuid.UUID) (*a.JobApplication, error) {
	done := r.S.guard(ctx)
	defer done()
	v := r.S.Apps[id]
	if v == nil {
		return nil, a.ErrNotFound
	}
	copy := appCopy(v)
	copy.History = nil
	return copy, nil
}

func (r Applications) Lock(ctx context.Context, id uuid.UUID) (*a.JobApplication, error) {
	if err := requireTransaction(ctx); err != nil {
		return nil, err
	}
	ctx.Value(transactionKey{}).(*transaction).parent = id
	return r.GetByID(ctx, id)
}

func (r Applications) Create(ctx context.Context, v *a.JobApplication) error {
	if err := requireTransaction(ctx); err != nil {
		return err
	}
	for _, old := range r.S.Apps {
		if old.CandidateID == v.CandidateID && old.VacancyID == v.VacancyID && !old.CurrentStage.IsTerminal() {
			return a.ErrActiveApplicationExists
		}
	}
	r.S.Apps[v.ID] = appCopy(v)
	return nil
}

func (r Applications) Update(ctx context.Context, v *a.JobApplication, expected int64) error {
	if err := requireParent(ctx, v.ID); err != nil {
		return err
	}
	old := r.S.Apps[v.ID]
	if old == nil {
		return a.ErrNotFound
	}
	if old.Version != expected || v.Version != expected+1 {
		return a.ErrVersionConflict
	}
	copy := appCopy(v)
	copy.History = append(append([]a.StageTransition(nil), old.History...), v.History...)
	r.S.Apps[v.ID] = copy
	return nil
}

func (r Applications) GetActiveByCandidateAndVacancy(ctx context.Context, candidate, vacancy uuid.UUID) (*a.JobApplication, error) {
	done := r.S.guard(ctx)
	defer done()
	for _, v := range r.S.Apps {
		if v.CandidateID == candidate && v.VacancyID == vacancy && !v.CurrentStage.IsTerminal() {
			return appCopy(v), nil
		}
	}
	return nil, a.ErrNotFound
}

func (r Applications) GetStage(ctx context.Context, id uuid.UUID) (a.PipelineStage, error) {
	v, err := r.GetByID(ctx, id)
	if err != nil {
		return "", err
	}
	return v.CurrentStage, nil
}

func (r Applications) LockStage(ctx context.Context, id uuid.UUID) (a.PipelineStage, error) {
	v, err := r.Lock(ctx, id)
	if err != nil {
		return "", err
	}
	return v.CurrentStage, nil
}

type Interviews struct{ S *Store }

func (r Interviews) GetByID(ctx context.Context, id uuid.UUID) (*i.Interview, error) {
	done := r.S.guard(ctx)
	defer done()
	v := r.S.Interviews[id]
	if v == nil {
		return nil, i.ErrNotFound
	}
	return interviewCopy(v), nil
}

func (r Interviews) Lock(ctx context.Context, id uuid.UUID) (*i.Interview, error) {
	v, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := requireParent(ctx, v.ApplicationID); err != nil {
		return nil, err
	}
	return v, nil
}

func (r Interviews) Create(ctx context.Context, v *i.Interview) error {
	if err := requireParent(ctx, v.ApplicationID); err != nil {
		return err
	}
	r.S.Interviews[v.ID] = interviewCopy(v)
	return nil
}

func (r Interviews) Update(ctx context.Context, v *i.Interview, expected int64) error {
	if err := requireParent(ctx, v.ApplicationID); err != nil {
		return err
	}
	old := r.S.Interviews[v.ID]
	if old == nil {
		return i.ErrNotFound
	}
	if old.Version != expected || v.Version != expected+1 {
		return i.ErrVersionConflict
	}
	r.S.Interviews[v.ID] = interviewCopy(v)
	return nil
}

func (r Interviews) ListByApplicationID(ctx context.Context, id uuid.UUID) ([]*i.Interview, error) {
	done := r.S.guard(ctx)
	defer done()
	out := []*i.Interview{}
	for _, v := range r.S.Interviews {
		if v.ApplicationID == id {
			out = append(out, interviewCopy(v))
		}
	}
	return out, nil
}

type Offers struct{ S *Store }

func (r Offers) GetByID(ctx context.Context, id uuid.UUID) (*o.JobOffer, error) {
	done := r.S.guard(ctx)
	defer done()
	v := r.S.Offers[id]
	if v == nil {
		return nil, o.ErrNotFound
	}
	return offerCopy(v), nil
}

func (r Offers) Lock(ctx context.Context, id uuid.UUID) (*o.JobOffer, error) {
	v, err := r.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := requireParent(ctx, v.ApplicationID); err != nil {
		return nil, err
	}
	return v, nil
}

func (r Offers) Create(ctx context.Context, v *o.JobOffer) error {
	if err := requireParent(ctx, v.ApplicationID); err != nil {
		return err
	}
	for _, old := range r.S.Offers {
		if old.ApplicationID == v.ApplicationID && (old.Status == o.StatusDraft || old.Status == o.StatusSent) {
			return o.ErrInvalidStatus
		}
	}
	r.S.Offers[v.ID] = offerCopy(v)
	return nil
}

func (r Offers) Update(ctx context.Context, v *o.JobOffer, expected int64) error {
	if err := requireParent(ctx, v.ApplicationID); err != nil {
		return err
	}
	old := r.S.Offers[v.ID]
	if old == nil {
		return o.ErrNotFound
	}
	if old.Version != expected || v.Version != expected+1 {
		return o.ErrVersionConflict
	}
	r.S.Offers[v.ID] = offerCopy(v)
	return nil
}

func (r Offers) GetByApplicationID(ctx context.Context, id uuid.UUID) (*o.JobOffer, error) {
	done := r.S.guard(ctx)
	defer done()
	for _, v := range r.S.Offers {
		if v.ApplicationID == id {
			return offerCopy(v), nil
		}
	}
	return nil, o.ErrNotFound
}

type Outbox struct{ S *Store }

func (r Outbox) Save(ctx context.Context, m e.Message) error {
	if err := requireTransaction(ctx); err != nil {
		return err
	}
	if r.S.FailOutbox || (r.S.FailOutboxAt > 0 && len(r.S.Messages)+1 == r.S.FailOutboxAt) {
		return errors.New("outbox unavailable")
	}
	if m.AggregateVersion != nil {
		v := *m.AggregateVersion
		m.AggregateVersion = &v
	}
	r.S.Messages = append(r.S.Messages, m)
	return nil
}

type Clock struct{ Time time.Time }

func (c *Clock) Now() time.Time { return c.Time }

type IDs struct{}

func (IDs) New() uuid.UUID { return uuid.New() }

func (r Offers) GetActiveByApplicationID(ctx context.Context, id uuid.UUID) (*o.JobOffer, error) {
	done := r.S.guard(ctx)
	defer done()
	for _, of := range r.S.Offers {
		if of.ApplicationID == id && (of.Status == o.StatusDraft || of.Status == o.StatusSent) {
			return offerCopy(of), nil
		}
	}
	return nil, o.ErrNotFound
}

func (r Applications) History(ctx context.Context, id uuid.UUID) ([]a.StageTransition, error) {
	done := r.S.guard(ctx)
	defer done()
	v := r.S.Apps[id]
	if v == nil {
		return nil, a.ErrNotFound
	}
	return append([]a.StageTransition(nil), v.History...), nil
}

func (r Applications) ListScoped(ctx context.Context, candidate, vacancy, after uuid.UUID, limit int) ([]*a.JobApplication, error) {
	done := r.S.guard(ctx)
	defer done()
	var items []*a.JobApplication
	for _, app := range r.S.Apps {
		if app.ID.String() > after.String() && (app.CandidateID == candidate || app.VacancyID == vacancy) {
			items = append(items, appCopy(app))
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ID.String() < items[j].ID.String() })
	return items[:min(len(items), limit)], nil
}
