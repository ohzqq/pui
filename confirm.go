package pui

import (
	"errors"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
)

type Confirm struct {
	titleFunc func() string
	wrapTitle bool
	descFunc  func() string
	selsFunc  func() []huh.Option[string]
	wrapDesc  bool
	Value     bool
	form      *huh.Form
	hasSels   bool
	opts      []string
}

type ConfirmOpt func(*Confirm)

type ConfirmDesc func() string

func NewConfirm(opts ...ConfirmOpt) *Confirm {
	c := &Confirm{opts: []string{}}
	c.setOpts(opts...)
	if c.titleFunc == nil {
		c.titleFunc = NewTitle("execute?")
	}
	if c.descFunc == nil {
		c.descFunc = NewDesc("")
	}
	return c
}

func (c *Confirm) setOpts(opts ...ConfirmOpt) *Confirm {
	for _, opt := range opts {
		opt(c)
	}
	return c
}

func (c *Confirm) NewField(val *bool, opts ...ConfirmOpt) huh.Field {
	c.setOpts(opts...)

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

func (c *Confirm) NewForm(opts ...ConfirmOpt) *Confirm {
	fields := []huh.Field{}
	if c.selsFunc != nil {
		var opt string
		sel := huh.NewSelect[string]().
			OptionsFunc(c.selsFunc, nil).
			Value(&opt)
		fields = append(fields, sel.WithTheme(theme))
	}
	fields = append(fields, c.NewField(&c.Value, opts...).WithTheme(theme))
	c.form = huh.NewForm(
		huh.NewGroup(fields...),
	).
		WithProgramOptions(tea.WithAltScreen())
	return c
}

func (c *Confirm) Run(exec func() error) error {
	err := c.form.Run()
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

//func (c *Confirm) NewForm(val *bool, opts ...confirmOpt) huh.Form {
//}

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

func WithSelections(fn func() []huh.Option[string]) ConfirmOpt {
	return func(c *Confirm) {
		c.selsFunc = fn
	}
}
