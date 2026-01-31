package pui

import (
	"github.com/charmbracelet/huh"
)

type SelectField struct {
	selected []string
	opts     []string
	single   bool
}

func NewSelectForm() *SelectField {
	field := &SelectField{}
	return field
}

func (s *SelectField) Print(sels []string) error {
	for _, sel := range sels {
		println(sel)
	}
	return nil
}

func (s *SelectField) Options(opts []string) *SelectField {
	s.opts = opts
	return s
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
