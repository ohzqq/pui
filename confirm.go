package pui

import (
	"errors"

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

func NewConfirm(opts ...ConfirmOpt) *ConfirmField {
	c := &ConfirmField{
		opts:      []string{},
		titleFunc: NewTitleFunc("execute?"),
	}
	c.field = huh.NewConfirm().
		Value(&c.Value).
		Affirmative("execute").
		Negative("cancel")
	c.setOpts(opts...)
	return c
}

func (c *ConfirmField) setOpts(opts ...ConfirmOpt) *ConfirmField {
	for _, opt := range opts {
		opt(c)
	}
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

func (c *ConfirmField) NewForm(opts ...ConfirmOpt) *huh.Form {
	c.setOpts(opts...)
	fields := []huh.Field{}
	if c.selsFunc != nil {
		var opt string
		sel := NewSelectFieldFunc(c.selsFunc).
			Value(&opt)
		fields = append(fields, sel.WithTheme(theme))
	}
	fields = append(fields, c.NewField().WithTheme(theme))
	return newForm(fields...)
}

func (c *ConfirmField) Run(exec func() error, opts ...ConfirmOpt) error {
	form := c.NewForm(opts...)
	err := form.Run()
	if err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return ErrActionCancelled
		}
		return err
	}
	if !c.Value {
		return ErrActionCancelled
	}
	return exec()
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

func WithTitle(fn func() string) ConfirmOpt {
	return func(c *ConfirmField) {
		c.titleFunc = fn
	}
}

func WithDesc(fn func() string) ConfirmOpt {
	return func(c *ConfirmField) {
		c.descFunc = fn
	}
}

func WithSelections(fn func() []huh.Option[string]) ConfirmOpt {
	return func(c *ConfirmField) {
		c.selsFunc = fn
	}
}
