package pui

import (
	"github.com/charmbracelet/huh"
)

type ConfirmField struct {
	field     *huh.Confirm
	title     string
	titleFunc func() string
	descFunc  func() string
	hasDesc   bool
	selsFunc  func() []huh.Option[string]
	execFunc  func() error
	Value     bool
	hasSels   bool
	opts      []string
}

type ConfirmOpt func(*ConfirmField)

type ConfirmDesc func() string

func NewConfirm() *ConfirmField {
	c := &ConfirmField{
		opts:      []string{},
		titleFunc: NewTitleFunc("execute?"),
	}
	c.field = huh.NewConfirm().
		Value(&c.Value).
		Affirmative("execute").
		Negative("cancel")
	return c
}

func (c *ConfirmField) NewField() huh.Field {
	conf := huh.NewConfirm().
		TitleFunc(c.titleFunc, nil).
		Value(&c.Value).
		Affirmative("execute").
		Negative("cancel")
	if c.descFunc != nil {
		conf.DescriptionFunc(c.descFunc, nil)
	}
	return conf
}

func (c *ConfirmField) newField() *huh.Confirm {
	return huh.NewConfirm().
		TitleFunc(c.titleFunc, nil).
		Value(&c.Value).
		Affirmative("execute").
		Negative("cancel")
}

func (c *ConfirmField) NewDescField() huh.Field {
	if c.hasDesc {
		c.field.DescriptionFunc(c.descFunc, nil)
	}
	return c.field.WithTheme(theme)
}

func NewConfirmField(desc ConfirmDesc, val *bool) huh.Field {
	c := huh.NewConfirm().
		Title("perform op?").
		Value(val).
		DescriptionFunc(desc, nil).
		Affirmative("execute").
		Negative("cancel").
		WithTheme(theme)
	return c
}
