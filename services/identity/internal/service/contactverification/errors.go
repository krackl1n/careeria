package contactverification

import "errors"

var ErrChallengeUnavailable = errors.New("contact verification challenge is unavailable")

var ErrCodeMismatch = errors.New("verification code does not match")
