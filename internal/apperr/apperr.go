package apperr

import "errors"

// ErrValidation marks invalid input or a violated business rule. The HTTP
// layer maps it to 400; every other error maps to 500.
var ErrValidation = errors.New("validation")
