package pui

import "github.com/charmbracelet/huh"

type SelectField struct {
	sels     []string
	selsFunc func([]string) []string
	opts     []huh.Option[string]
	multi    bool
	confirm  bool
}

func NewSelectForm() *SelectField {
	return &SelectField{selsFunc: func(sels []string) []string { return sels }}
}

func (s *SelectField) Selections() []string {
	return s.selsFunc(s.sels)
}

func (s *SelectField) NewField(opts []string) huh.Field {
	f := NewSelectField(opts).Value(&s.sels)
	return f.WithTheme(theme)
}

func (s *SelectField) Run() error {
	return nil
}

func NewSelectField(opts []string) *huh.MultiSelect[string] {
	sel := huh.NewMultiSelect[string]().
		Options(huh.NewOptions(opts...)...).
		Title("select")
	return sel
}
