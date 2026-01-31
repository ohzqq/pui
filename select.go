package pui

import (
	"github.com/charmbracelet/huh"
)

type SelectField struct {
	selsFunc func([]string) []string
	exec     func([]string) error
	hasExec  bool
	sep      string
	selected []string
	opts     []string
	single   bool
}

func Select(choices []string, opts ...Option) ([]string, error) {
	return NewForm().Select(choices, opts...)
}

func NewSelectForm() *SelectField {
	field := &SelectField{
		selsFunc: func(sels []string) []string { return sels },
	}
	field.exec = field.Print
	return field
}

func (s *SelectField) Selections() []string {
	return s.selsFunc(s.selected)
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
			Title("select").
			WithTheme(theme)
	}
	return huh.NewMultiSelect[string]().
		Options(opts...).
		Value(&s.selected).
		Title("select").
		WithTheme(theme)
}

func (s *SelectField) Run() ([]string, error) {
	form := newForm(s.Field())
	err := runForm(form)
	if err != nil {
		return nil, err
	}
	if s.hasExec {
		err = s.exec(s.selected)
		if err != nil {
			return nil, err
		}
	}
	return s.selected, nil
}

func NewMultiSelectField(opts []string, vals ...string) *huh.MultiSelect[string] {
	sel := huh.NewMultiSelect[string]().
		Options(huh.NewOptions(opts...)...).
		Value(&vals).
		Title("select")
	return sel
}

func NewSelectField(opts []string, vals ...string) *huh.Select[string] {
	sel := huh.NewSelect[string]().
		Options(huh.NewOptions(opts...)...).
		Title("select")
	if len(vals) > 0 {
		sel.Value(&vals[0])
	}
	return sel
}

func NewSelectFieldFunc(fn func() []huh.Option[string]) *huh.Select[string] {
	sel := huh.NewSelect[string]().
		OptionsFunc(fn, nil).
		Title("select")
	return sel
}
