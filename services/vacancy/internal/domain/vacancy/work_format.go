package vacancy

import "fmt"

type WorkFormat string

const (
	WorkOffice WorkFormat = "OFFICE"
	WorkRemote WorkFormat = "REMOTE"
	WorkHybrid WorkFormat = "HYBRID"
)

var workFormats = map[WorkFormat]struct{}{
	WorkOffice: {},
	WorkRemote: {},
	WorkHybrid: {},
}

func (v WorkFormat) Validate() error {
	if _, ok := workFormats[v]; !ok {
		return fmt.Errorf("%w: unknown work format %q", ErrInvalidDetails, v)
	}
	return nil
}
