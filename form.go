package pui

import (
	"errors"
	"io"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
)

type Form struct {
	confirmSels bool

	sel      *SelectField
	selExec  func() [][]string
	selTitle func() string

	confirm      *Confirm
	confirmExec  func() error
	confirmDesc  func() string
	confirmTitle func() string
	confirmed    bool

	out io.Writer
	in  io.Reader
}

type Option func(f *Form)

func NewForm(opts ...Option) *Form {
	form := &Form{
		confirm:      NewConfirm(),
		sel:          NewSelectForm(),
		confirmTitle: func() string { return "execute?" },
		selTitle:     func() string { return "select" },
		out:          os.Stdout,
		in:           os.Stdin,
	}
	form.selExec = func() [][]string {
		if !form.confirmSels {
			form.WriteSelections()
			return [][]string{form.sel.selected}
		}
		return [][]string{form.sel.selected}
	}
	form.confirmExec = form.WriteSelections
	for _, opt := range opts {
		opt(form)
	}
	return form
}

func (form *Form) WriteSelections() error {
	_, err := form.Write(form.Bytes())
	if err != nil {
		return err
	}
	return nil
}

func (form *Form) Write(p []byte) (int, error) {
	return form.out.Write(p)
}

func (form *Form) WriteTo(w io.Writer) (int, error) {
	form.out = w
	return form.Write(form.Bytes())
}

func (form *Form) String() string {
	sels := strings.Join(form.sel.selected, "\n")
	sels += "\n"
	return sels
}

func (form *Form) Bytes() []byte {
	return []byte(form.String())
}

func (f *Form) selField() huh.Field {
	if f.sel.single {
		f.sel.selected = append(f.sel.selected, "")
		return NewSelectField(f.sel.opts).Value(&f.sel.selected[0]).WithTheme(theme)
	}
	return NewMultiSelectField(f.sel.opts).Value(&f.sel.selected).WithTheme(theme)
}

func (f *Form) Run() error {
	selForm := newForm(f.selField())
	err := selForm.Run()
	if err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return ErrActionCancelled
		}
		return err
	}
	if f.confirmSels {
		sels := f.sel.selected
		if f.sel.single {
			sels = f.sel.selected
		}
		if len(sels) < 1 {
			return nil
		}
		err = f.confirm.Run(
			f.confirmExec,
			WithSelections(
				func() []huh.Option[string] {
					return huh.NewOptions(sels...)
				}),
		)
		return err
	} else {
		f.selExec()
		return nil
	}
	return nil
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

func WithConfirmExec(exec func() error) Option {
	return func(f *Form) {
		f.confirmExec = exec
	}
}

func WithSelectionExec(exec func([]string) error) Option {
	return func(f *Form) {
		f.sel.exec = exec
		f.sel.hasExec = true
	}
}

func WithSep(sep string) Option {
	return func(sel *Form) {
		sel.sel.sep = sep
	}
}

func WithSingle() Option {
	return func(sel *Form) {
		sel.sel.single = true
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

func (f *Form) ConfirmSelections(selsFn func() []string, exec func() error, opts ...Option) error {
	for _, opt := range opts {
		opt(f)
	}
	sel := NewSelectForm().Options(selsFn())
	sel.single = true
	conf := NewConfirm()
	form := newForm(sel.Field(), conf.field)
	err := runForm(form)
	if err != nil {
		return err
	}
	if conf.Value {
		return exec()
	}
	return nil
}

func (f *Form) selz(opts []string, exec func([]string) error, desc ...func([]string) ConfirmDesc) error {
	sel := NewMultiSelectField(opts).Value(&f.sel.selected)
	form := f.NewForm(sel)
	err := form.Run()
	if err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return ErrActionCancelled
		}
		return err
	}
	if len(desc) > 0 {
		return f.confz(desc[0](f.sel.selected), func() error { return exec(f.sel.selected) })
	}
	return exec(f.sel.selected)
}

func (f *Form) confz(desc ConfirmDesc, exec func() error) error {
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

var theme *huh.Theme = huh.ThemeCatppuccin()

type ActionCancelledErr struct{}

func (a ActionCancelledErr) Error() string {
	return "action cancelled"
}

var ErrActionCancelled = ActionCancelledErr{}
