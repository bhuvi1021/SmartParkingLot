package pricing

import "errors"

var (
	ErrNoPoliciesConfigured = errors.New("no pricing policies configured")
	ErrNoApplicablePolicy   = errors.New("no applicable pricing policy")
)
