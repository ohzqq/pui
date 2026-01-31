package pui

import (
	"errors"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
)

type Form struct {
	sel     *SelectField
	confirm *ConfirmField
	theme   *huh.Theme
}

var theme *huh.Theme = huh.ThemeCatppuccin()

func NewForm(opts ...Option) *Form {
	form := &Form{
		confirm: NewConfirmField(),
		sel:     NewSelectField(),
		theme:   huh.ThemeCatppuccin(),
	}
	for _, opt := range opts {
		opt(form)
	}
	return form
}

func Select(choices []string, opts ...Option) ([]string, error) {
	opts = append(opts, WithSingleSelection())
	return NewForm().Select(choices, opts...)
}

func MultiSelect(choices []string, opts ...Option) ([]string, error) {
	return NewForm().MultiSelect(choices, opts...)
}

func Confirm(opts ...Option) (bool, error) {
	return NewForm().Confirm(opts...)
}

func ConfirmSelections(sels []string, opts ...Option) (bool, error) {
	return NewForm().ConfirmSelections(sels, opts...)
}

func (f *Form) Select(choices []string, opts ...Option) ([]string, error) {
	f.sel.opts = choices
	for _, opt := range opts {
		opt(f)
	}
	form := newForm(f.sel.Field().WithTheme(f.theme))
	err := runForm(form)
	if err != nil {
		return nil, err
	}
	return f.sel.selected, nil
}

func (f *Form) MultiSelect(choices []string, opts ...Option) ([]string, error) {
	f.sel.opts = choices
	for _, opt := range opts {
		opt(f)
	}
	form := newForm(f.sel.Field().WithTheme(f.theme))
	err := runForm(form)
	if err != nil {
		return nil, err
	}
	return f.sel.selected, nil
}

func (f *Form) Confirm(opts ...Option) (bool, error) {
	for _, opt := range opts {
		opt(f)
	}
	form := newForm(f.confirm.field)
	err := runForm(form)
	if err != nil {
		return false, err
	}
	return f.confirm.Value, nil
}

func (f *Form) ConfirmSelections(sels []string, opts ...Option) (bool, error) {
	if len(sels) < 1 {
		return false, ErrNoSelection
	}
	for _, opt := range opts {
		opt(f)
	}
	frm := NewForm(WithOptions(sels...), WithSingleSelection())
	form := newForm(frm.sel.Field().WithTheme(f.theme), frm.confirm.field)
	err := runForm(form)
	if err != nil {
		return false, err
	}
	return frm.confirm.Value, nil
}

func WrapFormString(val string) (func() string, any) {
	return func() string { return val }, nil
}

func newForm(fields ...huh.Field) *huh.Form {
	return huh.NewForm(
		huh.NewGroup(fields...),
	).WithProgramOptions(tea.WithAltScreen())
}

func runForm(form *huh.Form) error {
	err := form.Run()
	if err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return ErrActionCancelled
		}
		return err
	}
	return nil
}

type ActionCancelledErr struct{}

func (a ActionCancelledErr) Error() string {
	return "action cancelled"
}

var ErrActionCancelled = ActionCancelledErr{}

type NoSelectionErr struct{}

func (a NoSelectionErr) Error() string {
	return "a least one option needs to be selected"
}

var ErrNoSelection = NoSelectionErr{}
