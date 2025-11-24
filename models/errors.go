package models

import "errors"

var ErrPasswordSame = errors.New("new password cannot be the same as the old password")
