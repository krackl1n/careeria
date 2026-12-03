package resume

import (
	"context"

	domain "github.com/krackl1n/careeria/services/candidate/internal/domain"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/file"
	"github.com/krackl1n/careeria/services/candidate/internal/domain/resumeversion"
)

func (s *Service) transitionObservation(ctx context.Context, v *resumeversion.Version, o file.Observation) error {
	save := func(change func(int64) error) error {
		before := v.Snapshot().Version
		if err := change(before); err != nil {
			return err
		}
		if before == v.Snapshot().Version {
			return nil
		}
		return s.deps.Versions.Update(ctx, v, before)
	}
	if err := save(func(version int64) error { return v.BindFile(version, o.FileID, s.deps.Core.Now()) }); err != nil {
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
		return save(func(version int64) error { return v.Expire(version, s.deps.Core.Now()) })
	}
	if err := save(func(version int64) error { return v.StartChecking(version, s.deps.Core.Now()) }); err != nil {
		return err
	}
	switch status {
	case resumeversion.Checking:
		return nil
	case resumeversion.Ready:
		return save(func(version int64) error { return v.MarkReady(version, *o.Metadata, s.deps.Core.Now()) })
	case resumeversion.Rejected:
		return save(func(version int64) error { return v.Reject(version, s.deps.Core.Now()) })
	default:
		return domain.ErrDependency
	}
}
