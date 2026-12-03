package education

import ()

func cloneState(s State) State { s.Details = cloneDetails(s.Details); return s }
