package resumepreference

import ()

func (a *Preference) Snapshot() State { return cloneState(a.state) }
