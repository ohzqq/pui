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

	sels     []string
	opts     []string
	selExec  func() [][]string
	multi    bool
	selTitle func() string

	confirmForm  *Confirm
	confirmExec  func() error
	confirmDesc  func() string
	confirmTitle func() string
	confirmed    bool

	out io.Writer
	in  io.Reader
}

type Option func(f *Select)

func NewForm(opts ...Option) *Select {
	form := &Select{
		confirmForm:  NewConfirm(),
		confirmTitle: func() string { return "execute?" },
		selTitle:     func() string { return "select" },
		out:          os.Stdout,
		in:           os.Stdin,
	}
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

func (form *Select) Write(p []byte) (int, error) {
	return form.out.Write(p)
}

func (form *Select) WriteTo(w io.Writer) (int, error) {
	form.out = w
	return form.Write(form.Bytes())
}

func (form *Select) String() string {
	sels := strings.Join(form.sels, "\n")
	sels += "\n"
	return sels
}

func (form *Select) Bytes() []byte {
	return []byte(form.String())
}

func (f *Select) Run() error {
	selField := NewMultiSelectField(f.opts).Value(&f.sels)
	selForm := newForm(selField.WithTheme(theme))
	err := selForm.Run()
	if err != nil {
		if errors.Is(err, huh.ErrUserAborted) {
			return ErrActionCancelled
		}
		return err
	}
	if f.confirmSels {
		conf := f.confirmForm.NewForm(
			WithSelections(
				func() []huh.Option[string] {
					return huh.NewOptions(f.sels...)
				}),
		)
		return conf.Run(f.confirmExec)
	}
	f.selExec()
	return nil
}

func WithOptions(opts ...string) Option {
	return func(f *Select) {
		f.opts = opts
	}
}

func WithConfirmation() Option {
	return func(f *Select) {
		f.confirmSels = true
	}
}

func WithExec(exec func() error) Option {
	return func(f *Select) {
		f.confirmExec = exec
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
