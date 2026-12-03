package skillset

import ()

func (a *SkillSet) Snapshot() State { return cloneState(a.state) }
