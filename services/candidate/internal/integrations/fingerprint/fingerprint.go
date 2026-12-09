package fingerprint

import (
	"github.com/google/uuid"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/education"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/experience"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
)

type Fingerprint struct{}

func (Fingerprint) Profile(actor uuid.UUID, details profile.Presentation) (string, error) {
	return Hash(struct {
		Actor   uuid.UUID
		Details profile.Presentation
	}{
		actor,
		details,
	})
}

func (Fingerprint) Experience(actor, candidate uuid.UUID, details experience.Employment) (string, error) {
	return Hash(struct {
		Actor     uuid.UUID
		Candidate uuid.UUID
		Details   experience.Employment
	}{
		actor,
		candidate,
		details,
	})
}

func (Fingerprint) Education(actor, candidate uuid.UUID, details education.Studies) (string, error) {
	return Hash(struct {
		Actor     uuid.UUID
		Candidate uuid.UUID
		Details   education.Studies
	}{
		actor,
		candidate,
		details,
	})
}

func (Fingerprint) Resume(actor, candidate uuid.UUID, title, language, filename string) (string, error) {
	return Hash(struct {
		Actor     uuid.UUID
		Candidate uuid.UUID
		Title     string
		Language  string
		Filename  string
	}{
		actor,
		candidate,
		title,
		language,
		filename,
	})
}

func (Fingerprint) ResumeVersion(actor, candidate, resume uuid.UUID, filename string) (string, error) {
	return Hash(struct {
		Actor     uuid.UUID
		Candidate uuid.UUID
		Resume    uuid.UUID
		Filename  string
	}{
		actor,
		candidate,
		resume,
		filename,
	})
}
