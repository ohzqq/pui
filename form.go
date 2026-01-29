package pui

import (
	"errors"

	"github.com/charmbracelet/huh"
)

type Form struct {
	opts []string
}

func NewForm() *Form {
	return &Form{}
}

func (f *Form) Select(opts []string, exec func([]string) error, desc ...func([]string) ConfirmDesc) error {
	sel := NewSelectField(opts).Value(&f.opts)
	form := huh.NewForm(huh.NewGroup(sel.WithTheme(theme)))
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
	form := huh.NewForm(huh.NewGroup(NewConfirmField(desc, &ok)))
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

var theme *huh.Theme = huh.ThemeCatppuccin()

type ActionCancelledErr struct{}

func (a ActionCancelledErr) Error() string {
	return "action cancelled"
}

var ErrActionCancelled = ActionCancelledErr{}
