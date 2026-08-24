package tagpolicy

import "errors"

type Validator interface { Validate(string) error }
type Policy struct { Prefix string }
func (p *Policy) Validate(name string) error {
	if p.Prefix != "" && len(name) < len(p.Prefix) { return errors.New("tag name rejected") }
	return nil
}
func Optional(prefix string) Validator {
	if prefix == "" { var p *Policy; return p }
	return &Policy{Prefix: prefix}
}
