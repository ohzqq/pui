package pui

import (
	"errors"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
)

type Form struct {
	confirmSels bool

	sel *SelectField

	confirm   *ConfirmField
	confirmed bool

	theme *huh.Theme
}

var theme *huh.Theme = huh.ThemeCatppuccin()

type Option func(f *Form)

func NewForm(opts ...Option) *Form {
	form := &Form{
		confirm: NewConfirm(),
		sel:     NewSelectForm(),
		theme:   huh.ThemeCatppuccin(),
	}
	for _, opt := range opts {
		opt(form)
	}
	return form
}

func Select(choices []string, opts ...Option) ([]string, error) {
	return NewForm().Select(choices, opts...)
}

func Confirm(opts ...Option) (bool, error) {
	return NewForm().Confirm(opts...)
}

func ConfirmSelections(sels []string, opts ...Option) (bool, error) {
	return NewForm().ConfirmSelections(sels, opts...)
}

func WithOptions(opts ...string) Option {
	return func(f *Form) {
		f.sel.opts = opts
	}
}

func WithConfirmation() Option {
	return func(f *Form) {
		f.confirmSels = true
	}
}

func WithConfirmationDesc(desc func() string) Option {
	return func(f *Form) {
		f.confirmSels = true
		f.confirm.field.DescriptionFunc(desc, nil)
	}
}

func WithConfirmTitle(title string) Option {
	return func(f *Form) {
		f.confirm.field.TitleFunc(WrapFormString(title))
	}
}

func WithSingleSelection() Option {
	return func(form *Form) {
		form.sel.single = true
	}
}

func WithTheme(theme *huh.Theme) Option {
	return func(form *Form) {
		form.theme = theme
	}
}

func (f *Form) Select(choices []string, opts ...Option) ([]string, error) {
	f.sel.opts = choices
	for _, opt := range opts {
		opt(f)
	}
	return f.sel.Run()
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
	for _, opt := range opts {
		opt(f)
	}
	frm := NewForm(WithOptions(sels...), WithSingleSelection())
	form := newForm(frm.sel.Field(), frm.confirm.field)
	err := runForm(form)
	if err != nil {
		return false, err
	}
	return frm.confirm.Value, nil
}

func (f *Form) NewForm(field huh.Field) *huh.Form {
	return huh.NewForm(
		huh.NewGroup(
			field.WithTheme(theme),
		),
	).WithProgramOptions(tea.WithAltScreen())
}

func WrapFormString(val string) (func() string, any) {
	return func() string { return val }, nil
}

func NewDescFunc(desc string) func() string {
	return func() string { return desc }
}

func NewTitleFunc(title string) func() string {
	return func() string { return title }
}

func NewOptionsFunc(opts []string) func() []huh.Option[string] {
	return func() []huh.Option[string] {
		return huh.NewOptions(opts...)
	}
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
