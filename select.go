package pui

import (
	"github.com/charmbracelet/huh"
)

type SelectField struct {
	one      *huh.Select[string]
	multi    *huh.MultiSelect[string]
	selected []string
	opts     []string
	single   bool
}

func NewSelectField() *SelectField {
	field := &SelectField{}
	field.one = huh.NewSelect[string]().
		Title("select one")
	field.multi = huh.NewMultiSelect[string]().
		Title("select many")
	return field
}

func (s *SelectField) Field() huh.Field {
	opts := huh.NewOptions(s.opts...)
	if s.single {
		if len(s.selected) < 1 {
			s.selected = append(s.selected, "")
		}
		s.one.Options(opts...).
			Value(&s.selected[0])
		return s.one
	}
	return s.multi.
		Options(opts...).
		Value(&s.selected)
}
