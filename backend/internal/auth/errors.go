package auth

import "errors"

var ErrForbidden = errors.New("forbidden: insufficient permissions")