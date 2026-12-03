package resume

import ()

func (a *Resume) Snapshot() State { return cloneState(a.state) }
