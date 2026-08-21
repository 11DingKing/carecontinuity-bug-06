package fundinglookup

import (
	"errors"
	"fmt"
)

var ErrBusinessUnavailable = errors.New("funding plan lookup unavailable")

type ErrorPolicy struct {
	Compatibility string
	Prefix        string
}

func (p ErrorPolicy) Normalize(err error) error {
	if err == nil {
		return nil
	}
	if p.Compatibility == "v1" {
		return fmt.Errorf("%s: %v", p.Prefix, err)
	}
	return fmt.Errorf("funding plan lookup: %w", err)
}
