package access

import "errors"

var ErrDenied = errors.New("access denied")
var ErrUnavailable = errors.New("authorization unavailable")
