package skillset

import ()

func cloneState(s State) State { s.Skills = append([]Skill(nil), s.Skills...); return s }
