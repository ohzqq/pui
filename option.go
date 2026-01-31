package pui

import "github.com/charmbracelet/huh"

type Option func(f *Form)

func WithOptions(opts ...string) Option {
	return func(f *Form) {
		f.sel.opts = opts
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
