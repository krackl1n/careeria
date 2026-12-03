package education

import ()

func (a *Education) Snapshot() State { return cloneState(a.state) }
