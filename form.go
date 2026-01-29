package pui

import (
	"errors"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
)

type Form struct {
	opts    []string
	form    *huh.Form
	confirm *Confirm
}

func NewForm() *Form {
	return &Form{
		confirm: NewConfirm(),
	}
}

func (f *Form) Select(opts []string, exec func([]string) error, desc ...func([]string) ConfirmDesc) error {
	sel := NewSelectField(opts).Value(&f.opts)
	form := f.NewForm(sel)
	err := form.Run()
	if err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return ErrActionCancelled
		}
		return err
	}
	if len(desc) > 0 {
		return f.Confirm(desc[0](f.opts), func() error { return exec(f.opts) })
	}
	return exec(f.opts)
}

func (f *Form) Confirm(desc ConfirmDesc, exec func() error) error {
	var ok bool
	form := f.NewForm(NewConfirmField(desc, &ok))
	err := form.Run()
	if err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return ErrActionCancelled
		}
		return err
	}
	if !ok {
		return ErrActionCancelled
	}
	return exec()
}

//func (f *Form) RunConfirm(c *Confirm, exec func() error) error {
//  var ok bool
//  form := huh.NewForm(huh.NewGroup(
//    c.NewField(&ok)),
//  )
//}

func (f *Form) NewForm(field huh.Field) *huh.Form {
	return huh.NewForm(
		huh.NewGroup(
			field.WithTheme(theme),
		),
	).WithProgramOptions(tea.WithAltScreen())
}

func newForm(fields ...huh.Field) *huh.Form {
	return huh.NewForm(
		huh.NewGroup(fields...),
	).WithProgramOptions(tea.WithAltScreen())
}

func NewDesc(desc string) func() string {
	return func() string { return desc }
}

func NewTitle(title string) func() string {
	return func() string { return title }
}

var theme *huh.Theme = huh.ThemeCatppuccin()

type ActionCancelledErr struct{}

func (a ActionCancelledErr) Error() string {
	return "action cancelled"
}

var ErrActionCancelled = ActionCancelledErr{}
