package preferences

import ()

func cloneState(s State) State { s.Details = s.Details.clone(); return s }
