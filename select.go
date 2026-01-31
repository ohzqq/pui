package pui

import (
	"github.com/charmbracelet/huh"
)

type SelectField struct {
	selected []string
	opts     []string
	single   bool
}

func NewSelectField() *SelectField {
	field := &SelectField{}
	return field
}

func (s *SelectField) Field() huh.Field {
	opts := huh.NewOptions(s.opts...)
	if s.single {
		if len(s.selected) < 1 {
			s.selected = append(s.selected, "")
		}
		return huh.NewSelect[string]().
			Options(opts...).
			Value(&s.selected[0]).
			Title("select")
	}
	return huh.NewMultiSelect[string]().
		Options(opts...).
		Value(&s.selected).
		Title("select")
}
