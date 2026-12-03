package experience

import ()

func (a *Experience) Snapshot() State { return cloneState(a.state) }
