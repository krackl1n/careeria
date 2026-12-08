package resumeupload

import (
	"fmt"
	"time"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/profile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resume"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumefile"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

type Upload struct {
	Resume         *resume.Resume
	Version        *resumeversion.Version
	Upload         *resumefile.UploadInstructions
	ProfileVersion int64
}

type ObservationAction uint8

const (
	Keep ObservationAction = iota
	Apply
	CancelArchived
	ReleaseLate
)

func (u Upload) Review(p *profile.Profile, o resumefile.Observation, expected int64) (ObservationAction, error) {
	if err := u.Version.VerifyObservation(o, p.IdentityID, p.ID); err != nil {
		return Keep, err
	}
	if (u.Version.Status != resumeversion.Uploading && u.Version.Status != resumeversion.Checking && u.Version.Status != resumeversion.Ready) || u.Resume.Lifecycle == resume.Deleted {
		return ReleaseLate, nil
	}
	if u.Version.Status == resumeversion.Ready {
		return Keep, u.Version.ConfirmReady(o)
	}
	if expected > 0 {
		if err := u.Version.ExpectVersion(expected); err != nil {
			return Keep, err
		}
	}
	if p.Lifecycle != profile.Active {
		return CancelArchived, nil
	}
	return Apply, nil
}

func (u *Upload) ApplyFile(p *profile.Profile, o resumefile.Observation, now time.Time) error {
	if err := u.Resume.RequireActive(); err != nil {
		return err
	}
	if err := u.Version.RequireUnfinished(); err != nil {
		return err
	}
	if err := u.Version.ObserveFile(o, now); err != nil {
		return err
	}
	if p.Lifecycle == profile.Active && u.Version.Status == resumeversion.Ready && u.Resume.ActiveVersionID == nil {
		return u.Resume.ActivateVersion(u.Version, now)
	}
	return nil
}

func (u Upload) RequireBegin(p *profile.Profile, hash string) error {
	if err := u.Version.MatchFingerprint(hash); err != nil {
		return err
	}
	if err := p.RequireActive(); err != nil {
		return err
	}
	if err := u.Resume.RequireActive(); err != nil {
		return err
	}
	if u.Version.Status == resumeversion.Ready {
		return nil
	}
	return u.Version.RequireUnfinished()
}

func (u Upload) RequireInstructions() error {
	if u.Version.Status == resumeversion.Uploading && u.Upload == nil {
		return fmt.Errorf("%w: upload instructions are missing", domain.ErrDependency)
	}
	return nil
}

func (u Upload) NeedsCleanup() bool {
	return u.Version.Status == resumeversion.Rejected || u.Version.Status == resumeversion.Expired
}

func (u Upload) Ready() bool { return u.Version.Status == resumeversion.Ready }
func (u Upload) Event() string {
	if u.Ready() {
		return "ResumeVersionReady"
	}
	return "ResumeVersionChanged"
}

func (u Upload) PrepareCompletion(p *profile.Profile, expected, profileExpected int64) (bool, error) {
	if err := u.Version.ExpectVersion(expected); err != nil {
		return false, err
	}
	if err := p.ExpectVersion(profileExpected); err != nil {
		return false, err
	}
	if err := p.RequireActive(); err != nil {
		return false, err
	}
	if err := u.Resume.RequireActive(); err != nil {
		return false, err
	}
	if u.Ready() {
		return true, nil
	}
	return false, u.Version.RequireUnfinished()
}
