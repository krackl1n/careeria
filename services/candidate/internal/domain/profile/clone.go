package profile

import ()

func cloneState(s State) State { s.Details.Links = append([]Link(nil), s.Details.Links...); return s }
