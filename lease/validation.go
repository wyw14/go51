package lease

import "errors"

var ErrInvalid = errors.New("invalid leasestore value")

func Validate(e LeaseRecord) error {
	if e.ID == "" { return ErrInvalid }
	if e.Priority <= 0 { return ErrInvalid }
	return nil
}
