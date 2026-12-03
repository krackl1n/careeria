package resume

import (
	"context"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
	file "github.com/krackl1n/careeria/services/candidate/internal/file"
)

func (s *Service) transitionObservation(ctx context.Context, v *resumeversion.Version, o file.Observation) error {
	save := func(change func(int64) error) error {
		before := v.Version
		if err := change(before); err != nil {
			return err
		}

		if before == v.Version {
			return nil
		}

		return s.deps.Versions.Update(ctx, v, before)
	}
	if err := save(func(version int64) error { return v.BindFile(o.FileID, s.now()) }); err != nil {
		return err
	}

	status := o.Status
	if status == resumeversion.Ready && !s.limits.AllowsFile(o.Metadata.MIMEType, o.Metadata.SizeBytes) {
		status = resumeversion.Rejected
	}

	if status == resumeversion.Uploading {
		return nil
	}

	if status == resumeversion.Expired {
		return save(func(version int64) error { return v.Expire(s.now()) })
	}

	if err := save(func(version int64) error { return v.StartChecking(s.now()) }); err != nil {
		return err
	}

	switch status {
	case resumeversion.Checking:
		return nil
	case resumeversion.Ready:
		return save(func(version int64) error { return v.MarkReady(*o.Metadata, s.now()) })
	case resumeversion.Rejected:
		return save(func(version int64) error { return v.Reject(s.now()) })
	default:
		return domain.ErrDependency
	}
}
