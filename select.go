package pui

import "github.com/charmbracelet/huh"

type SelectField struct {
	selsFunc func([]string) []string
	sels     []string
	opts     []huh.Option[string]
	multi    bool
	sel      string
	confirm  bool
}

func NewSelectForm() *SelectField {
	return &SelectField{selsFunc: func(sels []string) []string { return sels }}
}

func (s *SelectField) Selections() []string {
	return s.selsFunc(s.sels)
}

func (s *SelectField) NewField(opts []string) huh.Field {
	f := NewMultiSelectField(opts).Value(&s.sels)
	return f.WithTheme(theme)
}

func (s *SelectField) Run() error {
	return nil
}

func NewMultiSelectField(opts []string) *huh.MultiSelect[string] {
	sel := huh.NewMultiSelect[string]().
		Options(huh.NewOptions(opts...)...).
		Title("select")
	return sel
}

func NewSelectField(opts []string) *huh.Select[string] {
	sel := huh.NewSelect[string]().
		Options(huh.NewOptions(opts...)...).
		Title("select")
	return sel
}

func NewSelectFieldFunc(fn func() []huh.Option[string]) *huh.Select[string] {
	sel := huh.NewSelect[string]().
		OptionsFunc(fn, nil).
		Title("select")
	return sel
}
