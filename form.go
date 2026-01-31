package pui

import (
	"errors"
	"io"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
)

type Select struct {
	confirmSels bool
	exec        func(string) error

	*SelectField
	selExec  func() [][]string
	selTitle func() string
	sel      string

	confirmForm  *Confirm
	selsFunc     func() []huh.Option[string]
	confirmExec  func() error
	confirmDesc  func() []string
	confirmTitle func() string
	confirmed    bool

	out io.Writer
	in  io.Reader
}

type Option func(f *Select)

func NewForm(opts ...Option) *Select {
	form := &Select{
		SelectField:  NewSelectForm(),
		confirmForm:  NewConfirm(),
		confirmTitle: func() string { return "execute?" },
		selTitle:     func() string { return "select" },
		out:          os.Stdout,
		in:           os.Stdin,
	}
	form.exec = form.writeSel
	form.selExec = func() [][]string {
		if !form.confirmSels {
			form.WriteSelections()
			return [][]string{form.sels}
		}
		return [][]string{form.sels}
	}
	form.confirmExec = form.WriteSelections
	for _, opt := range opts {
		opt(form)
	}
	return form
}

func (form *Select) WriteSelections() error {
	_, err := form.Write(form.Bytes())
	if err != nil {
		return err
	}
	return nil
}

func (form *Select) writeSel(sel string) error {
	sel = sel + "\n"
	_, err := form.Write([]byte(sel))
	return err
}

func (form *Select) writeSels(sels []string) error {
	selz := strings.Join(sels, "\n")
	selz += "\n"
	_, err := form.Write([]byte(selz))
	return err
}

func (form *Select) Write(p []byte) (int, error) {
	return form.out.Write(p)
}

func (form *Select) WriteTo(w io.Writer) (int, error) {
	form.out = w
	return form.Write(form.Bytes())
}

func (form *Select) String() string {
	selz := strings.Join(form.sels, "\n")
	selz += "\n"
	return selz
}

func (form *Select) Bytes() []byte {
	return []byte(form.String())
}

func (f *Select) selField() huh.Field {
	if f.single {
		return NewSelectField(f.opts).Value(&f.sel).WithTheme(theme)
	}
	return NewMultiSelectField(f.opts).Value(&f.sels).WithTheme(theme)
}

func (f *Select) Run() error {
	selForm := newForm(f.selField())
	err := selForm.Run()
	if err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return ErrActionCancelled
		}
		return err
	}
	if f.confirmSels {
		exec := func() error {
			for _, sel := range f.sels {
				err := f.exec(sel)
				if err != nil {
					return err
				}
			}
			return nil
		}
		sels := f.sels
		if f.single {
			sels = []string{f.sel}
		}
		if len(sels) < 1 {
			return nil
		}
		if f.sep == "" {
			f.sep = " > "
		}
		selected := f.confirmOpts(f.sels)
		opts := []ConfirmOpt{
			WithSelectionsFunc(f.selsFunc),
		}
		err = f.confirmForm.Run(exec, opts...)
		return err
	} else {
		for _, sel := range f.sels {
			err := f.exec(sel)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func WithOptions(opts ...string) Option {
	return func(f *Select) {
		f.opts = opts
	}
}

func WithConfirmation(opts ...ConfirmOpt) Option {
	return func(f *Select) {
		f.confirmSels = true
		f.confirmForm = NewConfirm(opts...)
	}
}

func WithExec(exec func(string) error) Option {
	return func(f *Select) {
		f.exec = exec
	}
}

func WithConfirmExec(exec func() error) Option {
	return func(f *Select) {
		f.confirmExec = exec
	}
}

func WithSep(sep string) Option {
	return func(sel *Select) {
		sel.sep = sep
	}
}

func (f *Select) Select(opts []string, exec func([]string) error, desc ...func([]string) ConfirmDesc) error {
	sel := NewMultiSelectField(opts).Value(&f.sels)
	form := f.NewForm(sel)
	err := form.Run()
	if err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return ErrActionCancelled
		}
		return err
	}
	if len(desc) > 0 {
		return f.Confirm(desc[0](f.sels), func() error { return exec(f.sels) })
	}
	return exec(f.sels)
}

func (f *Select) Confirm(desc ConfirmDesc, exec func() error) error {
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

func (f *Select) NewForm(field huh.Field) *huh.Form {
	return huh.NewForm(
		huh.NewGroup(
			field.WithTheme(theme),
		),
	).WithProgramOptions(tea.WithAltScreen())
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
