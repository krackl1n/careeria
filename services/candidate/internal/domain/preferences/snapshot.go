package preferences

import ()

func (a *Preferences) Snapshot() State { return cloneState(a.state) }
