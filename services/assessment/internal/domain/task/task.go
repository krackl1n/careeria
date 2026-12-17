package task

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/google/uuid"

	domain "github.com/krackl1n/careeria/services/assessment/internal/domain"
)

var languageID = regexp.MustCompile(`^[a-z][a-z0-9_+.-]*$`)

type Task struct {
	id              uuid.UUID
	revisionID      uuid.UUID
	title           string
	instructions    string
	testSuiteFileID uuid.UUID
	maximumScore    uint64
	position        uint32
	languages       []string
}

func New(id, revisionID uuid.UUID, title, instructions string, testSuiteFileID uuid.UUID, maximumScore uint64, position uint32, languages []string) (Task, error) {
	if id == uuid.Nil || revisionID == uuid.Nil || strings.TrimSpace(title) == "" || maximumScore == 0 {
		return Task{}, fmt.Errorf("%w: task identifiers, title and positive maximum score are required", domain.ErrInvalid)
	}
	seen := make(map[string]bool, len(languages))
	for _, language := range languages {
		if !languageID.MatchString(language) || seen[language] {
			return Task{}, fmt.Errorf("%w: invalid or duplicate task language", domain.ErrInvalid)
		}
		seen[language] = true
	}
	return Task{
		id:              id,
		revisionID:      revisionID,
		title:           strings.TrimSpace(title),
		instructions:    instructions,
		testSuiteFileID: testSuiteFileID,
		maximumScore:    maximumScore,
		position:        position,
		languages:       slices.Clone(languages),
	}, nil
}

func (t Task) ID() uuid.UUID              { return t.id }
func (t Task) RevisionID() uuid.UUID      { return t.revisionID }
func (t Task) Title() string              { return t.title }
func (t Task) Instructions() string       { return t.instructions }
func (t Task) TestSuiteFileID() uuid.UUID { return t.testSuiteFileID }
func (t Task) MaximumScore() uint64       { return t.maximumScore }
func (t Task) Position() uint32           { return t.position }
func (t Task) Languages() []string        { return slices.Clone(t.languages) }

func (t Task) RequireLanguage(language string) error {
	if !slices.Contains(t.languages, language) {
		return fmt.Errorf("%w: language is not allowed for task %s", domain.ErrUnsupportedLanguage, t.id)
	}
	return nil
}

func (t Task) RequireReady(automatic bool, supportedLanguages []string) error {
	if t.id == uuid.Nil || t.revisionID == uuid.Nil || t.title == "" || strings.TrimSpace(t.instructions) == "" || t.maximumScore == 0 || len(t.languages) == 0 {
		return fmt.Errorf("%w: task %s is incomplete", domain.ErrNotReady, t.id)
	}
	if automatic && t.testSuiteFileID == uuid.Nil {
		return fmt.Errorf("%w: task %s requires a test suite", domain.ErrNotReady, t.id)
	}
	for _, language := range t.languages {
		if !slices.Contains(supportedLanguages, language) {
			return fmt.Errorf("%w: task %s uses %s", domain.ErrUnsupportedLanguage, t.id, language)
		}
	}
	return nil
}
