package resumeversion

import ()

func (a *Version) Snapshot() State { return cloneState(a.state) }
