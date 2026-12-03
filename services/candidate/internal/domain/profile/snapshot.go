package profile

import ()

func (a *Profile) Snapshot() State { return cloneState(a.state) }
