package pui

import (
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/samber/lo"
)

type SelectField struct {
	selsFunc func([]string) []string
	exec     func([]string) ([]string, error)
	sep      string
	sels     []string
	opts     []string
	single   bool
}

type SelectOpt func(*SelectField)

func NewSelectForm() *SelectField {
	return &SelectField{
		selsFunc: func(sels []string) []string { return sels },
	}
}

func (s *SelectField) Selections() []string {
	return s.selsFunc(s.sels)
}

func (s *SelectField) Options(opts []string) *SelectField {
	s.opts = opts
	return s
}

func (s *SelectField) old() []string {
	if len(s.sels) > 0 {
		old := make([]string, len(s.sels))
		for i, sel := range s.sels {
			if idx := lo.IndexOf(s.opts, sel); idx > -1 {
				old[i] = s.opts[idx]
			}
		}
		return old
	}
	return []string{}
}

func (s *SelectField) NewField(opts []string) huh.Field {
	f := NewMultiSelectField(opts).Value(&s.sels)
	return f.WithTheme(theme)
}

func (s *SelectField) Field() huh.Field {
	opts := huh.NewOptions(s.opts...)
	if s.single {
		return huh.NewSelect[string]().
			Options(opts...).
			Value(&s.sels[0]).
			Title("select").
			WithTheme(theme)
	}
	return huh.NewMultiSelect[string]().
		Options(opts...).
		Value(&s.sels).
		Title("select").
		WithTheme(theme)
}

func (s *SelectField) Run() ([]string, error) {
	form := newForm(s.Field())
	err := runForm(form)
	if err != nil {
		return nil, err
	}
	return s.sels, nil
}

func (s *SelectField) confirmOpts(sels []string) []string {
	if s.sep == "" {
		return s.sels
	}
	old := s.old()
	selected := lo.Map(sels, func(sel string, idx int) string {
		return strings.Join([]string{old[idx], sel}, s.sep)
	})
	return selected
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
