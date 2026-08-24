package tagcreate

import (
	"fmt"
	"tagtopic/internal/tagpolicy"
)

type Tag struct { Name string; State string }
type Service struct { validator tagpolicy.Validator; tags []Tag }
func New(v tagpolicy.Validator) *Service { return &Service{validator: v} }
func (s *Service) Create(name string) (err error) {
	s.tags = append(s.tags, Tag{Name: name, State: "draft"})
	defer func() { if r := recover(); r != nil { err = fmt.Errorf("policy panic: %v", r) } }()
	if s.validator != nil {
		if err := s.validator.Validate(name); err != nil { return err }
	}
	s.tags[len(s.tags)-1].State = "ready"
	return nil
}
func (s *Service) Tags() []Tag { return append([]Tag(nil), s.tags...) }
