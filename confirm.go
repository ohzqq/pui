package pui

import "github.com/charmbracelet/huh"

type Confirm struct {
	titleFunc func() string
	wrapTitle bool
	descFunc  func() string
	wrapDesc  bool
	val       *bool
}

type ConfirmOpt func(*Confirm)

type ConfirmDesc func() string

func NewConfirm(val *bool, opts ...ConfirmOpt) *Confirm {
	c := &Confirm{
		val: val,
	}
	for _, opt := range opts {
		opt(c)
	}
	if c.titleFunc == nil {
		c.wrapTitle = true
	}
	if c.descFunc == nil {
		c.wrapDesc = true
	}
	return c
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
	return func(c *Confirm) {
		c.titleFunc = fn
	}
}

func WithDesc(fn func() string) ConfirmOpt {
	return func(c *Confirm) {
		c.descFunc = fn
	}
}
